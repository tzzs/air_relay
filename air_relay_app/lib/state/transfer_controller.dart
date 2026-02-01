import 'dart:async';
import 'dart:collection';
import 'dart:convert';
import 'dart:io';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/foundation.dart';
import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';

import '../ffi/service.dart';
import 'transfer_models.dart';

class TransferController extends ChangeNotifier {
  TransferController() {
    _initialize();
  }

  final AirRelayService _service = AirRelayService();
  final List<TransferItem> _transfers = [];
  final List<TransferItem> _history = [];
  final List<AirRelayDevice> _devices = [];

  String _status = 'Initializing...';
  Timer? _refreshTimer;

  UnmodifiableListView<TransferItem> get transfers => UnmodifiableListView(_transfers);
  UnmodifiableListView<TransferItem> get history => UnmodifiableListView(_history);
  UnmodifiableListView<AirRelayDevice> get devices => UnmodifiableListView(_devices);
  String get status => _status;
  bool get isInitialized => _service.isInitialized;

  Future<void> _initialize() async {
    try {
      final ok = await _service.initialize();
      if (!ok) {
        _status = 'Failed to initialize AirRelay core';
        notifyListeners();
        return;
      }

      _status = 'Ready';
      _service.setEventCallback(_handleEvent);
      _service.startDiscovery();
      _refreshDevices();
      _refreshTimer = Timer.periodic(const Duration(seconds: 4), (_) => _refreshDevices());
      notifyListeners();
    } catch (error) {
      _status = 'Error: $error';
      notifyListeners();
    }
  }

  void _handleEvent(AirRelayEvent event) {
    switch (event.type) {
      case AirRelayEventType.deviceFound:
        _status = 'Device found';
        _refreshDevices();
        break;
      case AirRelayEventType.deviceLost:
        _status = 'Device lost';
        _refreshDevices();
        break;
      case AirRelayEventType.error:
        _status = 'Error: ${event.data}';
        _markByEvent(event, TransferStatus.failed);
        break;
      case AirRelayEventType.success:
        _status = 'Operation successful';
        _markByEvent(event, TransferStatus.completed);
        break;
      case AirRelayEventType.progress:
        _status = 'Transfer in progress';
        break;
      case AirRelayEventType.canceled:
        _status = 'Transfer canceled';
        _markByEvent(event, TransferStatus.canceled);
        break;
    }
    _tryApplyProgress(event);
    notifyListeners();
  }

  void _tryApplyProgress(AirRelayEvent event) {
    if (event.data == null) return;
    try {
      final payload = jsonDecode(event.data.toString()) as Map<String, dynamic>;
      if (payload['type'] != 'progress') return;
      final id = payload['id'] as String?;
      final value = (payload['value'] as num?)?.toDouble();
      if (id == null || value == null) return;
      final index = _transfers.indexWhere((item) => item.id == id);
      if (index < 0) return;
      _transfers[index] = _transfers[index].copyWith(
        progress: value.clamp(0, 1),
        status: TransferStatus.inProgress,
        updatedAt: DateTime.now(),
      );
    } catch (_) {
      // Ignore malformed progress payloads.
    }
  }

  void _refreshDevices() {
    if (!_service.isInitialized) return;
    _devices
      ..clear()
      ..addAll(_service.getDevices());
    notifyListeners();
  }

  Future<void> pickAndQueueUploads() async {
    final result = await FilePicker.platform.pickFiles(allowMultiple: true);
    if (result == null) return;
    final paths = result.files.map((file) => file.path).whereType<String>().toList();
    if (paths.isEmpty) return;
    await queueUploads(paths);
  }

  Future<void> queueUploads(List<String> paths) async {
    for (final path in paths) {
      final name = p.basename(path);
      final transfer = TransferItem(
        id: _newId(),
        kind: TransferKind.upload,
        displayName: name,
        localPath: path,
        status: TransferStatus.queued,
        progress: 0,
        createdAt: DateTime.now(),
      );
      _transfers.insert(0, transfer);
      notifyListeners();
      await _startUpload(transfer);
    }
  }

  Future<void> startDownload({
    required String peerIp,
    required String fileId,
    String? savePath,
  }) async {
    if (peerIp.isEmpty || fileId.isEmpty) {
      _status = 'Peer IP and File ID are required for download.';
      notifyListeners();
      return;
    }
    final targetDir = savePath ?? await _defaultDownloadDir();
    final display = fileId.isEmpty ? 'Download' : fileId;
    final transfer = TransferItem(
      id: _newId(),
      kind: TransferKind.download,
      displayName: display,
      localPath: targetDir,
      status: TransferStatus.queued,
      progress: 0,
      createdAt: DateTime.now(),
      peerIp: peerIp,
      fileId: fileId,
      savePath: targetDir,
    );
    _transfers.insert(0, transfer);
    notifyListeners();
    await _startDownload(transfer, peerIp, fileId, targetDir);
  }

  Future<void> cancelTransfer(String id) async {
    final index = _transfers.indexWhere((item) => item.id == id);
    if (index < 0) return;
    final item = _transfers[index];
    _transfers[index] = item.copyWith(
      status: TransferStatus.canceled,
      updatedAt: DateTime.now(),
    );
    try {
      _service.cancelTransfer(id);
    } catch (_) {}
    _finalizeTransfer(_transfers[index]);
    notifyListeners();
  }

  Future<void> retryTransfer(String id) async {
    final index = _transfers.indexWhere((item) => item.id == id);
    if (index < 0) return;
    final item = _transfers[index];
    if (item.kind == TransferKind.upload) {
      await _startUpload(item.copyWith(status: TransferStatus.queued, progress: 0));
    } else {
      await _startDownload(
        item.copyWith(status: TransferStatus.queued, progress: 0),
        item.peerIp ?? '',
        item.fileId ?? '',
        item.savePath ?? '',
      );
    }
  }

  Future<void> _startUpload(TransferItem transfer) async {
    _replaceTransfer(transfer.copyWith(status: TransferStatus.inProgress, updatedAt: DateTime.now()));
    try {
      final fileId = _service.shareFileWithId(transfer.localPath, transfer.id);
      _replaceTransfer(transfer.copyWith(
        status: TransferStatus.completed,
        progress: 1,
        fileId: fileId,
        updatedAt: DateTime.now(),
      ));
    } catch (error) {
      _replaceTransfer(transfer.copyWith(
        status: TransferStatus.failed,
        errorMessage: error.toString(),
        updatedAt: DateTime.now(),
      ));
    }
    _finalizeTransferById(transfer.id);
    notifyListeners();
  }

  Future<void> _startDownload(
    TransferItem transfer,
    String peerIp,
    String fileId,
    String savePath,
  ) async {
    _replaceTransfer(transfer.copyWith(status: TransferStatus.inProgress, updatedAt: DateTime.now()));
    try {
      _service.downloadFileWithId(peerIp, fileId, savePath, transfer.id);
      _replaceTransfer(transfer.copyWith(
        status: TransferStatus.completed,
        progress: 1,
        updatedAt: DateTime.now(),
      ));
    } catch (error) {
      _replaceTransfer(transfer.copyWith(
        status: TransferStatus.failed,
        errorMessage: error.toString(),
        updatedAt: DateTime.now(),
      ));
    }
    _finalizeTransferById(transfer.id);
    notifyListeners();
  }

  void _markLatestFailed(String message) {
    final index = _transfers.indexWhere((item) => item.isActive);
    if (index < 0) return;
    _transfers[index] = _transfers[index].copyWith(
      status: TransferStatus.failed,
      errorMessage: message,
      updatedAt: DateTime.now(),
    );
    _finalizeTransfer(_transfers[index]);
  }

  void _markLatestCompleted() {
    final index = _transfers.indexWhere((item) => item.isActive);
    if (index < 0) return;
    _transfers[index] = _transfers[index].copyWith(
      status: TransferStatus.completed,
      progress: 1,
      updatedAt: DateTime.now(),
    );
    _finalizeTransfer(_transfers[index]);
  }

  void _markByEvent(AirRelayEvent event, TransferStatus status) {
    String? transferId;
    String? errorMessage;
    if (event.data != null) {
      try {
        final payload = jsonDecode(event.data.toString()) as Map<String, dynamic>;
        transferId = (payload['transferId'] ?? payload['id']) as String?;
        errorMessage = payload['error'] as String?;
      } catch (_) {}
    }

    if (transferId == null) {
      if (status == TransferStatus.failed) {
        _markLatestFailed(errorMessage ?? event.data.toString());
      } else if (status == TransferStatus.completed) {
        _markLatestCompleted();
      } else if (status == TransferStatus.canceled) {
        final index = _transfers.indexWhere((item) => item.isActive);
        if (index >= 0) {
          _transfers[index] = _transfers[index].copyWith(
            status: TransferStatus.canceled,
            updatedAt: DateTime.now(),
          );
          _finalizeTransfer(_transfers[index]);
        }
      }
      return;
    }

    final index = _transfers.indexWhere((item) => item.id == transferId);
    if (index < 0) return;
    _transfers[index] = _transfers[index].copyWith(
      status: status,
      progress: status == TransferStatus.completed ? 1 : _transfers[index].progress,
      errorMessage: status == TransferStatus.failed ? (errorMessage ?? event.data.toString()) : null,
      updatedAt: DateTime.now(),
    );
    _finalizeTransfer(_transfers[index]);
  }

  void _replaceTransfer(TransferItem updated) {
    final index = _transfers.indexWhere((item) => item.id == updated.id);
    if (index < 0) return;
    _transfers[index] = updated;
  }

  void _finalizeTransferById(String id) {
    final index = _transfers.indexWhere((item) => item.id == id);
    if (index < 0) return;
    _finalizeTransfer(_transfers[index]);
  }

  void _finalizeTransfer(TransferItem item) {
    if (item.isActive) return;
    if (_history.any((existing) => existing.id == item.id)) return;
    _history.insert(0, item);
  }

  Future<String> _defaultDownloadDir() async {
    if (kIsWeb) return '.';
    if (Platform.isMacOS || Platform.isWindows || Platform.isLinux) {
      final dir = await getDownloadsDirectory();
      return dir?.path ?? '.';
    }
    final docs = await getApplicationDocumentsDirectory();
    return docs.path;
  }

  String _newId() => DateTime.now().microsecondsSinceEpoch.toString();

  @override
  void dispose() {
    _refreshTimer?.cancel();
    super.dispose();
  }
}
