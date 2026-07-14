//go:build windows

package main

import (
	"encoding/json"
	"os/exec"
	"strings"
)

// psDNSEntry matches the PowerShell output structure.
type psDNSEntry struct {
	InterfaceAlias  string   `json:"InterfaceAlias"`
	ServerAddresses []string `json:"ServerAddresses"`
}

func detectCurrentDNS() []InterfaceDNS {
	var results []InterfaceDNS

	// Method 1: Try Get-DnsClientServerAddress via PowerShell (Windows 8+)
	if interfaces := getDNSViaPowerShell(); len(interfaces) > 0 {
		results = append(results, interfaces...)
		// Even if we got interfaces with empty DNS, don't fall through to ipconfig
		// as the PS method is more reliable
		if hasNonEmptyDNS(interfaces) {
			return results
		}
		// Try ipconfig as supplement if PS returned no DNS IPs
	}

	// Method 2: Fallback to ipconfig /all parsing
	if interfaces := getDNSViaIPConfig(); len(interfaces) > 0 {
		results = append(results, interfaces...)
	}

	return results
}

func hasNonEmptyDNS(interfaces []InterfaceDNS) bool {
	for _, iface := range interfaces {
		if len(iface.DNSServers) > 0 {
			return true
		}
	}
	return false
}

func getDNSViaPowerShell() []InterfaceDNS {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"Get-DnsClientServerAddress -AddressFamily IPv4 | "+
			"Select-Object InterfaceAlias, ServerAddresses | "+
			"ConvertTo-Json -Depth 3")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	text := strings.TrimSpace(string(output))
	if text == "" {
		return nil
	}

	// PowerShell returns an array even for a single result (with [...])
	var entries []psDNSEntry
	if err := json.Unmarshal([]byte(text), &entries); err != nil {
		// Try single object
		var entry psDNSEntry
		if err2 := json.Unmarshal([]byte(text), &entry); err2 != nil {
			return nil
		}
		entries = []psDNSEntry{entry}
	}

	var results []InterfaceDNS
	for _, e := range entries {
		var servers []string
		for _, s := range e.ServerAddresses {
			s = strings.TrimSpace(s)
			if s != "" {
				servers = append(servers, s)
			}
		}
		if e.InterfaceAlias != "" {
			results = append(results, InterfaceDNS{
				Name:       e.InterfaceAlias,
				DNSServers: servers,
				Source:     "powershell",
			})
		}
	}

	return results
}

func getDNSViaIPConfig() []InterfaceDNS {
	cmd := exec.Command("ipconfig", "/all")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(string(output), "\n")
	var results []InterfaceDNS
	var currentAdapter string
	var servers []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Detect adapter name — lines at column 0 that aren't blank continuation
		if trimmed != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			// Save previous adapter if it had DNS servers
			if currentAdapter != "" && len(servers) > 0 {
				results = append(results, InterfaceDNS{
					Name:       currentAdapter,
					DNSServers: servers,
					Source:     "ipconfig",
				})
			}
			currentAdapter = trimmed
			servers = nil
		}

		// Look for DNS Servers line
		if strings.Contains(trimmed, "DNS Servers") && strings.Contains(trimmed, ":") {
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 {
				val := strings.TrimSpace(parts[1])
				// Skip IPv6 addresses (contain ::)
				if val != "" && !strings.Contains(val, "::") {
					servers = append(servers, val)
				}
			}
		}
	}

	// Last adapter
	if currentAdapter != "" && len(servers) > 0 {
		results = append(results, InterfaceDNS{
			Name:       currentAdapter,
			DNSServers: servers,
			Source:     "ipconfig",
		})
	}

	return results
}
