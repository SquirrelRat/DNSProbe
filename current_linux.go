//go:build linux

package main

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
)

func detectCurrentDNS() []InterfaceDNS {
	var results []InterfaceDNS

	// Method 1: Try resolvectl (systemd-resolved)
	if interfaces := getDNSViaResolvectl(); len(interfaces) > 0 {
		results = append(results, interfaces...)
		return results
	}

	// Method 2: Parse /etc/resolv.conf
	if interfaces := getDNSViaResolvConf(); len(interfaces) > 0 {
		results = append(results, interfaces...)
	}

	return results
}

func getDNSViaResolvectl() []InterfaceDNS {
	cmd := exec.Command("resolvectl", "dns")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	var results []InterfaceDNS

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// Line format: "Link 2 (wlp2s0): 1.1.1.1 8.8.8.8"
		if strings.Contains(line, "Link") && strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				continue
			}
			header := strings.TrimSpace(parts[0]) // "Link 2 (wlp2s0)"
			dnsPart := strings.TrimSpace(parts[1])

			// Extract interface name from parentheses
			if idx := strings.LastIndex(header, "("); idx >= 0 {
				endIdx := strings.LastIndex(header, ")")
				if endIdx > idx {
					name := header[idx+1 : endIdx]
					var servers []string
					for _, s := range strings.Fields(dnsPart) {
						s = strings.TrimSpace(s)
						if s != "" {
							servers = append(servers, s)
						}
					}
					if len(servers) > 0 {
						results = append(results, InterfaceDNS{
							Name:       name,
							DNSServers: servers,
							Source:     "resolvectl",
						})
					}
				}
			}
		}
	}

	return results
}

func getDNSViaResolvConf() []InterfaceDNS {
	f, err := os.Open("/etc/resolv.conf")
	if err != nil {
		return nil
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var servers []string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "nameserver") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ip := parts[1]
				if ip != "" {
					servers = append(servers, ip)
				}
			}
		}
	}

	if len(servers) > 0 {
		return []InterfaceDNS{{
			Name:       "system",
			DNSServers: servers,
			Source:     "resolv.conf",
		}}
	}

	return nil
}
