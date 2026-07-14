//go:build darwin

package main

import (
	"bufio"
	"os/exec"
	"strings"
)

func detectCurrentDNS() []InterfaceDNS {
	cmd := exec.Command("scutil", "--dns")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	var results []InterfaceDNS
	var currentName string
	var servers []string
	inResolver := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "resolver #") {
			// Save previous resolver
			if currentName != "" && len(servers) > 0 {
				results = append(results, InterfaceDNS{
					Name:       currentName,
					DNSServers: servers,
					Source:     "scutil",
				})
			}
			currentName = line
			servers = nil
			inResolver = true
			continue
		}

		if !inResolver {
			continue
		}

		if strings.HasPrefix(line, "nameserver") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				servers = append(servers, parts[1])
			}
		}

		if strings.HasPrefix(line, "domain") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				currentName = parts[1]
			}
		}
	}

	// Last resolver
	if currentName != "" && len(servers) > 0 {
		results = append(results, InterfaceDNS{
			Name:       currentName,
			DNSServers: servers,
			Source:     "scutil",
		})
	}

	return results
}
