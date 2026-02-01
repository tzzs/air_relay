import 'dart:io';

import 'package:desktop_drop/desktop_drop.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:path/path.dart' as p;
import 'package:provider/provider.dart';

import 'ffi/service.dart';
import 'state/transfer_controller.dart';
import 'state/transfer_models.dart';

class AirRelayApp extends StatelessWidget {
  const AirRelayApp({super.key});

  @override
  Widget build(BuildContext context) {
    final baseTheme = ThemeData(
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFF1B8A87),
        brightness: Brightness.light,
      ),
      useMaterial3: true,
      textTheme: GoogleFonts.spaceGroteskTextTheme(),
    );

    return ChangeNotifierProvider(
      create: (_) => TransferController(),
      child: MaterialApp(
        title: 'AirRelay',
        theme: baseTheme.copyWith(
          scaffoldBackgroundColor: const Color(0xFFF7F5F1),
          cardColor: Colors.white,
        ),
        home: const AirRelayHomeScreen(),
      ),
    );
  }
}

class AirRelayHomeScreen extends StatefulWidget {
  const AirRelayHomeScreen({super.key});

  @override
  State<AirRelayHomeScreen> createState() => _AirRelayHomeScreenState();
}

class _AirRelayHomeScreenState extends State<AirRelayHomeScreen> with SingleTickerProviderStateMixin {
  final TextEditingController _peerIpController = TextEditingController();
  final TextEditingController _fileIdController = TextEditingController();
  final TextEditingController _savePathController = TextEditingController();

  late final AnimationController _introController = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 650),
  )..forward();

  bool _dragActive = false;

  @override
  void dispose() {
    _peerIpController.dispose();
    _fileIdController.dispose();
    _savePathController.dispose();
    _introController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<TransferController>();
    final isWide = MediaQuery.of(context).size.width >= 980;

    return DefaultTabController(
      length: 2,
      child: Scaffold(
        appBar: AppBar(
          title: const Text('AirRelay'),
          bottom: const TabBar(
            tabs: [
              Tab(text: 'Transfers'),
              Tab(text: 'History'),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            _buildTransfersTab(context, controller, isWide),
            _buildHistoryTab(context, controller),
          ],
        ),
      ),
    );
  }

  Widget _buildTransfersTab(BuildContext context, TransferController controller, bool isWide) {
    return Container(
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            Color(0xFFF7F5F1),
            Color(0xFFE9F3F2),
          ],
        ),
      ),
      child: SafeArea(
        child: LayoutBuilder(
          builder: (context, constraints) {
            return AnimatedBuilder(
              animation: _introController,
              builder: (context, child) {
                final t = Curves.easeOut.transform(_introController.value);
                return Opacity(
                  opacity: t,
                  child: Transform.translate(
                    offset: Offset(0, 24 * (1 - t)),
                    child: child,
                  ),
                );
              },
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: isWide
                    ? Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: _buildLeftPanel(context, controller)),
                          const SizedBox(width: 20),
                          Expanded(child: _buildTransfersList(controller)),
                          const SizedBox(width: 20),
                          SizedBox(width: 280, child: _buildDevicesPanel(controller)),
                        ],
                      )
                    : ListView(
                        children: [
                          _buildStatusCard(controller),
                          const SizedBox(height: 16),
                          _buildUploadPanel(context, controller),
                          const SizedBox(height: 16),
                          _buildDownloadPanel(controller),
                          const SizedBox(height: 16),
                          _buildTransfersList(controller),
                          const SizedBox(height: 16),
                          _buildDevicesPanel(controller),
                        ],
                      ),
              ),
            );
          },
        ),
      ),
    );
  }

  Widget _buildLeftPanel(BuildContext context, TransferController controller) {
    return Column(
      children: [
        _buildStatusCard(controller),
        const SizedBox(height: 16),
        _buildUploadPanel(context, controller),
        const SizedBox(height: 16),
        _buildDownloadPanel(controller),
      ],
    );
  }

  Widget _buildStatusCard(TransferController controller) {
    return Card(
      elevation: 0.8,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          children: [
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
              decoration: BoxDecoration(
                color: const Color(0xFF1B8A87).withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(999),
              ),
              child: Text(
                controller.isInitialized ? 'Online' : 'Offline',
                style: const TextStyle(fontWeight: FontWeight.w600),
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Text(
                controller.status,
                style: const TextStyle(fontSize: 16),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildUploadPanel(BuildContext context, TransferController controller) {
    final isDesktop = !kIsWeb && (Platform.isMacOS || Platform.isWindows || Platform.isLinux);

    return Card(
      elevation: 0.8,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              'Upload',
              style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
            ),
            const SizedBox(height: 12),
            if (isDesktop)
              DropTarget(
                onDragEntered: (_) => setState(() => _dragActive = true),
                onDragExited: (_) => setState(() => _dragActive = false),
                onDragDone: (details) {
                  final paths = details.files.map((file) => file.path).toList();
                  controller.queueUploads(paths);
                },
                child: _buildDropZone(),
              )
            else
              _buildDropZone(),
            const SizedBox(height: 12),
            Row(
              children: [
                ElevatedButton.icon(
                  onPressed: controller.pickAndQueueUploads,
                  icon: const Icon(Icons.upload_file),
                  label: const Text('Pick Files'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildDropZone() {
    return AnimatedContainer(
      duration: const Duration(milliseconds: 180),
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        color: _dragActive ? const Color(0xFFE1F4F2) : const Color(0xFFF3F6F5),
        borderRadius: BorderRadius.circular(16),
        border: Border.all(
          color: _dragActive ? const Color(0xFF1B8A87) : const Color(0xFFCED8D6),
          width: 1.4,
        ),
      ),
      child: Row(
        children: [
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              color: const Color(0xFF1B8A87),
              borderRadius: BorderRadius.circular(14),
            ),
            child: const Icon(Icons.cloud_upload_outlined, color: Colors.white),
          ),
          const SizedBox(width: 14),
          const Expanded(
            child: Text(
              'Drag files here to share instantly',
              style: TextStyle(fontSize: 15, fontWeight: FontWeight.w500),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildDownloadPanel(TransferController controller) {
    return Card(
      elevation: 0.8,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              'Download',
              style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
            ),
            const SizedBox(height: 12),
            _buildTextField(_peerIpController, 'Peer IP', '192.168.1.32'),
            const SizedBox(height: 10),
            _buildTextField(_fileIdController, 'File ID', 'Paste file id'),
            const SizedBox(height: 10),
            Row(
              children: [
                Expanded(child: _buildTextField(_savePathController, 'Save to', '/Downloads')),
                const SizedBox(width: 12),
                IconButton(
                  onPressed: () async {
                    final path = await FilePicker.platform.getDirectoryPath();
                    if (path == null) return;
                    setState(() => _savePathController.text = path);
                  },
                  icon: const Icon(Icons.folder_open),
                ),
              ],
            ),
            const SizedBox(height: 12),
            ElevatedButton.icon(
              onPressed: () {
                controller.startDownload(
                  peerIp: _peerIpController.text.trim(),
                  fileId: _fileIdController.text.trim(),
                  savePath: _savePathController.text.trim().isEmpty
                      ? null
                      : _savePathController.text.trim(),
                );
              },
              icon: const Icon(Icons.download),
              label: const Text('Start Download'),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildTextField(TextEditingController controller, String label, String hint) {
    return TextField(
      controller: controller,
      decoration: InputDecoration(
        labelText: label,
        hintText: hint,
        filled: true,
        fillColor: const Color(0xFFF5F5F4),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: BorderSide.none,
        ),
      ),
    );
  }

  Widget _buildTransfersList(TransferController controller) {
    if (controller.transfers.isEmpty) {
      return _buildEmptyCard('No active transfers yet.');
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Padding(
          padding: EdgeInsets.only(left: 4, bottom: 8),
          child: Text(
            'Active Transfers',
            style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
          ),
        ),
        ...controller.transfers.map((transfer) => _TransferCard(
              transfer: transfer,
              onCancel: () => controller.cancelTransfer(transfer.id),
              onRetry: () => controller.retryTransfer(transfer.id),
            )),
      ],
    );
  }

  Widget _buildHistoryTab(BuildContext context, TransferController controller) {
    if (controller.history.isEmpty) {
      return Center(child: _buildEmptyCard('No history yet.'));
    }

    return ListView(
      padding: const EdgeInsets.all(20),
      children: [
        const Padding(
          padding: EdgeInsets.only(left: 4, bottom: 8),
          child: Text(
            'Transfer History',
            style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
          ),
        ),
        ...controller.history.map((transfer) => _TransferCard(
              transfer: transfer,
              onCancel: null,
              onRetry: () => controller.retryTransfer(transfer.id),
              compact: true,
            )),
      ],
    );
  }

  Widget _buildDevicesPanel(TransferController controller) {
    return Card(
      elevation: 0.8,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              'Devices',
              style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
            ),
            const SizedBox(height: 12),
            if (controller.devices.isEmpty)
              const Text('No devices discovered yet.')
            else
              ...controller.devices.map((device) => _DeviceRow(device: device)),
          ],
        ),
      ),
    );
  }

  Widget _buildEmptyCard(String message) {
    return Card(
      elevation: 0.8,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(18)),
      child: Padding(
        padding: const EdgeInsets.all(22),
        child: Text(message, style: const TextStyle(fontSize: 16)),
      ),
    );
  }
}

class _TransferCard extends StatelessWidget {
  const _TransferCard({
    required this.transfer,
    required this.onCancel,
    required this.onRetry,
    this.compact = false,
  });

  final TransferItem transfer;
  final VoidCallback? onCancel;
  final VoidCallback? onRetry;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final color = _statusColor(transfer.status);
    final subtitle = transfer.kind == TransferKind.upload
        ? 'Upload · ${p.basename(transfer.localPath)}'
        : 'Download · ${transfer.peerIp ?? '-'}';

    return Card(
      elevation: 0.6,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Container(
                  width: 10,
                  height: 10,
                  decoration: BoxDecoration(color: color, shape: BoxShape.circle),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    transfer.displayName,
                    style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 16),
                  ),
                ),
                if (!compact && transfer.isActive)
                  IconButton(
                    onPressed: onCancel,
                    icon: const Icon(Icons.cancel),
                  ),
                if (transfer.isFailed || transfer.isCanceled)
                  IconButton(
                    onPressed: onRetry,
                    icon: const Icon(Icons.refresh),
                  ),
              ],
            ),
            const SizedBox(height: 6),
            Text(subtitle, style: const TextStyle(color: Colors.black54)),
            const SizedBox(height: 12),
            LinearProgressIndicator(
              value: transfer.progress,
              minHeight: 6,
              backgroundColor: const Color(0xFFE6E9E8),
              color: color,
            ),
            if (transfer.errorMessage != null) ...[
              const SizedBox(height: 8),
              Text(
                transfer.errorMessage!,
                style: const TextStyle(color: Colors.redAccent, fontSize: 12),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Color _statusColor(TransferStatus status) {
    switch (status) {
      case TransferStatus.queued:
        return const Color(0xFFB69400);
      case TransferStatus.inProgress:
        return const Color(0xFF1B8A87);
      case TransferStatus.completed:
        return const Color(0xFF1E9E53);
      case TransferStatus.failed:
        return const Color(0xFFD64545);
      case TransferStatus.canceled:
        return const Color(0xFF7B7B7B);
    }
  }
}

class _DeviceRow extends StatelessWidget {
  const _DeviceRow({required this.device});

  final AirRelayDevice device;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 10),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: const Color(0xFFF7F7F6),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          Icon(
            device.isOnline ? Icons.wifi_tethering : Icons.wifi_off,
            color: device.isOnline ? const Color(0xFF1B8A87) : Colors.grey,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(device.name, style: const TextStyle(fontWeight: FontWeight.w600)),
                Text('${device.addr}:${device.port}', style: const TextStyle(color: Colors.black54)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
