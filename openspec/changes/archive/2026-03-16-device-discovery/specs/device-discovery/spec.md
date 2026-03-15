## ADDED Requirements

### Requirement: Device can announce presence via mDNS
The AirRelay service SHALL broadcast its presence on the local network using mDNS protocol with service type `_airrelay._tcp`.

#### Scenario: Service starts broadcasting
- **WHEN** AirRelay service starts on a device
- **THEN** the device begins advertising its presence via mDNS with unique service instance name

### Requirement: Device can discover other AirRelay instances
The AirRelay service SHALL detect other AirRelay instances on the same local network through mDNS discovery.

#### Scenario: Discovering nearby devices
- **WHEN** mDNS discovery is active and other AirRelay instances are present on the network
- **THEN** the service detects and lists all available AirRelay instances with their IP addresses and service names

### Requirement: mDNS broadcast includes essential metadata
The mDNS advertisement SHALL include device name, IP address, and service port for peer-to-peer connectivity.

#### Scenario: Broadcasting device information
- **WHEN** AirRelay service announces itself via mDNS
- **THEN** the announcement includes device identification and connection details

### Requirement: Network topology changes detection
The AirRelay service SHALL detect when other devices join or leave the network and update the device list accordingly.

#### Scenario: Device joins network
- **WHEN** a new AirRelay instance joins the local network
- **THEN** the service detects the new device and adds it to the available devices list

#### Scenario: Device leaves network
- **WHEN** an AirRelay instance disappears from the network
- **THEN** the service removes the device from the available devices list after timeout