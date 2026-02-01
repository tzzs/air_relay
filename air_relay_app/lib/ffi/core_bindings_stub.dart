class AirRelayBindings {
  int initCore(String configJson) => 0;

  void startDiscovery(String serviceTag) {}

  String shareFile(String filePath) => '';

  String shareFileWithId(String filePath, String transferId) => '';

  void downloadFile(String peerIp, String fileId, String savePath) {}

  void downloadFileWithId(String peerIp, String fileId, String savePath, String transferId) {}

  String getDevices() => '[]';

  void setEventCallback(void Function(int eventType, String data) callback) {}

  void cancelTransfer(String transferId) {}
}
