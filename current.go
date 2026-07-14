package main

// DetectCurrentDNS returns a list of network interfaces with their DNS server configurations.
// Platform-specific implementations are in current_windows.go, current_linux.go, current_darwin.go.
func DetectCurrentDNS() []InterfaceDNS {
	return detectCurrentDNS()
}
