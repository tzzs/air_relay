// AirRelay Core FFI Bindings
// Dart bindings to interact with the Go core library

import 'dart:ffi';
import 'dart:io';

import 'package:ffi/ffi.dart';
// Native function pointer types
typedef InitCoreC = Int32 Function(Pointer<Utf8>);
typedef InitCoreDart = int Function(Pointer<Utf8>);

typedef StartDiscoveryC = Void Function(Pointer<Utf8>);
typedef StartDiscoveryDart = void Function(Pointer<Utf8>);

typedef ShareFileC = Pointer<Utf8> Function(Pointer<Utf8>);
typedef ShareFileDart = Pointer<Utf8> Function(Pointer<Utf8>);

typedef ShareFileWithIdC = Pointer<Utf8> Function(Pointer<Utf8>, Pointer<Utf8>);
typedef ShareFileWithIdDart = Pointer<Utf8> Function(Pointer<Utf8>, Pointer<Utf8>);

typedef DownloadFileC = Void Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>);
typedef DownloadFileDart = void Function(Pointer<Utf8>, Pointer<Utf8>, Pointer<Utf8>);

typedef DownloadFileWithIdC = Void Function(
  Pointer<Utf8>,
  Pointer<Utf8>,
  Pointer<Utf8>,
  Pointer<Utf8>,
);
typedef DownloadFileWithIdDart = void Function(
  Pointer<Utf8>,
  Pointer<Utf8>,
  Pointer<Utf8>,
  Pointer<Utf8>,
);

typedef GetDevicesC = Pointer<Utf8> Function();
typedef GetDevicesDart = Pointer<Utf8> Function();

typedef SetCallbackFunctionC = Void Function(Pointer);
typedef SetCallbackFunctionDart = void Function(Pointer);

typedef CancelTransferC = Void Function(Pointer<Utf8>);
typedef CancelTransferDart = void Function(Pointer<Utf8>);

// Callback function type for events from Go
typedef EventCallbackC = Void Function(Int32, Pointer<Utf8>);
typedef EventCallbackDart = void Function(int, Pointer<Utf8>);

// Event types corresponding to the Go constants
class EventType {
  static const int deviceFound = 0;
  static const int deviceLost = 1;
  static const int error = 2;
  static const int success = 3;
  static const int progress = 4;
  static const int canceled = 5;
}

// Main class for interacting with the AirRelay Go core
class AirRelayBindings {
  late final DynamicLibrary _library;

  // Function pointers
  late final InitCoreDart _initCore;
  late final StartDiscoveryDart _startDiscovery;
  late final ShareFileDart _shareFile;
  late final ShareFileWithIdDart _shareFileWithId;
  late final DownloadFileDart _downloadFile;
  late final DownloadFileWithIdDart _downloadFileWithId;
  late final GetDevicesDart _getDevices;
  late final SetCallbackFunctionDart _setCallbackFunction;
  late final CancelTransferDart _cancelTransfer;

  // Callback for handling events from the Go core
  static EventCallbackDart? _eventCallback;

  AirRelayBindings() {
    // Load the dynamic library based on platform
    _library = _openLibrary();

    // Look up the functions
    _initCore = _library.lookup<NativeFunction<InitCoreC>>('InitCore').asFunction<InitCoreDart>();
    _startDiscovery = _library.lookup<NativeFunction<StartDiscoveryC>>('StartDiscovery').asFunction<StartDiscoveryDart>();
    _shareFile = _library.lookup<NativeFunction<ShareFileC>>('ShareFile').asFunction<ShareFileDart>();
    _shareFileWithId =
        _library.lookup<NativeFunction<ShareFileWithIdC>>('ShareFileWithId').asFunction<ShareFileWithIdDart>();
    _downloadFile = _library.lookup<NativeFunction<DownloadFileC>>('DownloadFile').asFunction<DownloadFileDart>();
    _downloadFileWithId = _library
        .lookup<NativeFunction<DownloadFileWithIdC>>('DownloadFileWithId')
        .asFunction<DownloadFileWithIdDart>();
    _getDevices = _library.lookup<NativeFunction<GetDevicesC>>('GetDevices').asFunction<GetDevicesDart>();
    _setCallbackFunction = _library.lookup<NativeFunction<SetCallbackFunctionC>>('SetCallbackFunction').asFunction<SetCallbackFunctionDart>();
    _cancelTransfer = _library.lookup<NativeFunction<CancelTransferC>>('CancelTransfer').asFunction<CancelTransferDart>();
  }

  DynamicLibrary _openLibrary() {
    if (Platform.isIOS) {
      return DynamicLibrary.process();
    }

    final candidates = <String>[
      if (Platform.isAndroid) ...[
        'libairrelay.so',
        'libair_relay_core.so',
      ] else if (Platform.isMacOS) ...[
        'libairrelay.dylib',
        'libairrelay.so',
        'libair_relay_core.dylib',
      ] else if (Platform.isWindows) ...[
        'airrelay.dll',
        'air_relay_core.dll',
        'libairrelay.dll',
      ] else ...[
        'libairrelay.so',
        'libair_relay_core.so',
      ],
    ];

    for (final path in candidates) {
      try {
        if (!path.contains(Platform.pathSeparator)) {
          return DynamicLibrary.open(path);
        }
        if (File(path).existsSync()) {
          return DynamicLibrary.open(path);
        }
      } catch (_) {
        // Try next candidate.
      }
    }

    throw StateError(
      'Could not load AirRelay core library. Tried: ${candidates.join(", ")}',
    );
  }

  // Initialize the AirRelay core
  int initCore(String configJson) {
    final configPtr = configJson.toNativeUtf8();
    try {
      return _initCore(configPtr);
    } finally {
      calloc.free(configPtr);
    }
  }

  // Start device discovery
  void startDiscovery(String serviceTag) {
    final tagPtr = serviceTag.toNativeUtf8();
    try {
      _startDiscovery(tagPtr);
    } finally {
      calloc.free(tagPtr);
    }
  }

  // Share a file and return its ID
  String shareFile(String filePath) {
    final pathPtr = filePath.toNativeUtf8();
    try {
      final resultPtr = _shareFile(pathPtr);
      final result = resultPtr.toDartString();
      // Note: The C string returned by ShareFile needs to be freed by the Go side
      // This is a limitation of our current implementation
      return result;
    } finally {
      calloc.free(pathPtr);
    }
  }

  String shareFileWithId(String filePath, String transferId) {
    final pathPtr = filePath.toNativeUtf8();
    final idPtr = transferId.toNativeUtf8();
    try {
      final resultPtr = _shareFileWithId(pathPtr, idPtr);
      final result = resultPtr.toDartString();
      return result;
    } finally {
      calloc.free(pathPtr);
      calloc.free(idPtr);
    }
  }

  // Download a file from a peer
  void downloadFile(String peerIp, String fileId, String savePath) {
    final peerIpPtr = peerIp.toNativeUtf8();
    final fileIdPtr = fileId.toNativeUtf8();
    final savePathPtr = savePath.toNativeUtf8();

    try {
      _downloadFile(peerIpPtr, fileIdPtr, savePathPtr);
    } finally {
      calloc.free(peerIpPtr);
      calloc.free(fileIdPtr);
      calloc.free(savePathPtr);
    }
  }

  void downloadFileWithId(String peerIp, String fileId, String savePath, String transferId) {
    final peerIpPtr = peerIp.toNativeUtf8();
    final fileIdPtr = fileId.toNativeUtf8();
    final savePathPtr = savePath.toNativeUtf8();
    final idPtr = transferId.toNativeUtf8();
    try {
      _downloadFileWithId(peerIpPtr, fileIdPtr, savePathPtr, idPtr);
    } finally {
      calloc.free(peerIpPtr);
      calloc.free(fileIdPtr);
      calloc.free(savePathPtr);
      calloc.free(idPtr);
    }
  }

  // Get list of discovered devices as JSON string
  String getDevices() {
    final resultPtr = _getDevices();
    final result = resultPtr.toDartString();
    // Note: The C string returned by GetDevices needs to be freed by the Go side
    return result;
  }

  // Set callback function to receive events from the Go core
  void setEventCallback(void Function(int eventType, String data) callback) {
    // Store the Dart callback
    _eventCallback = (int eventType, Pointer<Utf8> dataPtr) {
      final data = dataPtr.toDartString();
      callback(eventType, data);
    };

    // Create a native callback function
    final nativeCallback = Pointer.fromFunction<EventCallbackC>(_eventCallbackWrapper);

    // Register the callback with the Go core
    _setCallbackFunction(nativeCallback);
  }

  void cancelTransfer(String transferId) {
    final idPtr = transferId.toNativeUtf8();
    try {
      _cancelTransfer(idPtr);
    } finally {
      calloc.free(idPtr);
    }
  }

  // Wrapper function for the native callback
  static void _eventCallbackWrapper(int eventType, Pointer<Utf8> dataPtr) {
    _eventCallback?.call(eventType, dataPtr);
  }
}
