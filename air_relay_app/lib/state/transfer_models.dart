import 'package:flutter/foundation.dart';

enum TransferKind { upload, download }

enum TransferStatus { queued, inProgress, completed, failed, canceled }

@immutable
class TransferItem {
  const TransferItem({
    required this.id,
    required this.kind,
    required this.displayName,
    required this.localPath,
    required this.status,
    required this.progress,
    required this.createdAt,
    this.updatedAt,
    this.peerIp,
    this.fileId,
    this.savePath,
    this.errorMessage,
  });

  final String id;
  final TransferKind kind;
  final String displayName;
  final String localPath;
  final TransferStatus status;
  final double progress;
  final DateTime createdAt;
  final DateTime? updatedAt;
  final String? peerIp;
  final String? fileId;
  final String? savePath;
  final String? errorMessage;

  bool get isActive => status == TransferStatus.inProgress || status == TransferStatus.queued;
  bool get isDone => status == TransferStatus.completed;
  bool get isFailed => status == TransferStatus.failed;
  bool get isCanceled => status == TransferStatus.canceled;

  TransferItem copyWith({
    TransferStatus? status,
    double? progress,
    DateTime? updatedAt,
    String? peerIp,
    String? fileId,
    String? savePath,
    String? errorMessage,
  }) {
    return TransferItem(
      id: id,
      kind: kind,
      displayName: displayName,
      localPath: localPath,
      status: status ?? this.status,
      progress: progress ?? this.progress,
      createdAt: createdAt,
      updatedAt: updatedAt ?? this.updatedAt,
      peerIp: peerIp ?? this.peerIp,
      fileId: fileId ?? this.fileId,
      savePath: savePath ?? this.savePath,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}
