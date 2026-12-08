// AirRelay Service
// High-level API for the AirRelay file sharing functionality

import 'dart:convert';
import 'core_bindings.dart';

// Represents a discovered AirRelay device
class AirRelayDevice {
  final String name;
  final String addr;
  final int port;
  final List<String> info;
  final int lastSeen;
  final bool isOnline;

  AirRelayDevice({
    required this.name,
    required this.addr,
    required this.port,
    required this.info,
    required this.lastSeen,
    required this.isOnline,
  });

  factory AirRelayDevice.fromJson(Map<String, dynamic> json) {
    return AirRelayDevice(
      name: json['name'] ?? '',
      addr: json['addr'] ?? '',
      port: json['port'] ?? 0,
      info: List<String>.from(json['info'] ?? []),
      lastSeen: json['lastSeen'] ?? 0,
      isOnline: json['isOnline'] ?? false,
    );
  }
}

// Enum for event types
enum AirRelayEventType {
  deviceFound,
  deviceLost,
  error,
  success,
  progress,
  canceled,
}

// Event class for callbacks
class AirRelayEvent {
  final AirRelayEventType type;
  final dynamic data;

  AirRelayEvent(this.type, this.data);
}

class AirRelayService {
  final AirRelayBindings _bindings = AirRelayBindings();
  bool _initialized = false;

  // Callback for receiving events from the core
  void Function(AirRelayEvent event)? _eventCallback;

  // Initialize the AirRelay core
  Future<bool> initialize({Map<String, dynamic>? config}) async {
    if (_initialized) return true;

    // Default configuration
    final defaultConfig = <String, dynamic>{
      'log_level': 'info',
      'port': 8080,
      'storage_dir': './downloads'
    };

    // Merge with provided config
    if (config != null) {
      defaultConfig.addAll(config);
    }

    final configJson = jsonEncode(defaultConfig);
    final result = _bindings.initCore(configJson);

    if (result == 0) {
      _initialized = true;
      return true;
    }

    return false;
  }

  // Set callback to receive events from the core
  void setEventCallback(void Function(AirRelayEvent event) callback) {
    _eventCallback = callback;

    // Register the low-level callback. Under the test-only stub define the Go
    // core never runs, so registering a native callback (which the test VM
    // cannot invoke from a Go thread) is skipped; production is unchanged.
    if (const bool.fromEnvironment('AIRRELAY_USE_STUB_FFI')) return;

    // Register the low-level callback
    _bindings.setEventCallback((eventType, data) {
      AirRelayEventType eventEnum;

      switch (eventType) {
        case 0: // EventDeviceFound
          eventEnum = AirRelayEventType.deviceFound;
          break;
        case 1: // EventDeviceLost
          eventEnum = AirRelayEventType.deviceLost;
          break;
        case 2: // EventError
          eventEnum = AirRelayEventType.error;
          break;
        case 3: // EventSuccess
          eventEnum = AirRelayEventType.success;
          break;
        case 4: // EventProgress
          eventEnum = AirRelayEventType.progress;
          break;
        case 5: // EventCanceled
          eventEnum = AirRelayEventType.canceled;
          break;
        default:
          // Unknown event type, treat as error
          eventEnum = AirRelayEventType.error;
          data = '{"error": "Unknown event type: $eventType"}';
      }

      _eventCallback?.call(AirRelayEvent(eventEnum, data));
    });
  }

  // Start device discovery
  void startDiscovery({String serviceTag = '_airrelay._tcp'}) {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    // Test-only stub define: no Go core is running to discover over mDNS.
    if (const bool.fromEnvironment('AIRRELAY_USE_STUB_FFI')) return;

    _bindings.startDiscovery(serviceTag);
  }

  // Share a file and return its ID
  String shareFile(String filePath) {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    return _bindings.shareFile(filePath);
  }

  String shareFileWithId(String filePath, String transferId) {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    return _bindings.shareFileWithId(filePath, transferId);
  }

  // Download a file from a peer
  void downloadFile(String peerIp, String fileId, String savePath) {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    _bindings.downloadFile(peerIp, fileId, savePath);
  }

  void downloadFileWithId(
      String peerIp, String fileId, String savePath, String transferId) {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    _bindings.downloadFileWithId(peerIp, fileId, savePath, transferId);
  }

  // Get list of discovered devices
  List<AirRelayDevice> getDevices() {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    final jsonStr = _bindings.getDevices();
    final jsonList = jsonDecode(jsonStr) as List<dynamic>;

    return jsonList.map((json) => AirRelayDevice.fromJson(json)).toList();
  }

  void cancelTransfer(String transferId) {
    if (!_initialized) {
      throw Exception('AirRelayService not initialized');
    }

    _bindings.cancelTransfer(transferId);
  }

  // Check if service is initialized
  bool get isInitialized => _initialized;
}
