package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed providers.json
var providersData []byte

// knownProviders holds all the DNS providers loaded at startup.
var knownProviders []Provider

func init() {
	if err := json.Unmarshal(providersData, &knownProviders); err != nil {
		panic("failed to load embedded providers.json: " + err.Error())
	}
}

// LoadProviders returns all known DNS providers.
func LoadProviders() []Provider {
	return knownProviders
}

// FindProvider looks up a provider by name (case-insensitive, partial match).
// First tries exact match, then case-insensitive, then prefix match.
func FindProvider(name string) (*Provider, bool) {
	lower := strings.ToLower(name)

	// Exact match (case-insensitive)
	for i := range knownProviders {
		if strings.EqualFold(knownProviders[i].Name, name) {
			return &knownProviders[i], true
		}
	}

	// Prefix match
	for i := range knownProviders {
		if strings.HasPrefix(strings.ToLower(knownProviders[i].Name), lower) {
			return &knownProviders[i], true
		}
	}

	// Contains match
	for i := range knownProviders {
		if strings.Contains(strings.ToLower(knownProviders[i].Name), lower) {
			return &knownProviders[i], true
		}
	}

	return nil, false
}

// ResolveProvider takes a name or IP string and returns a Provider.
// If it's an IP (not a known name), returns a minimal provider for that IP.
func ResolveProvider(nameOrIP string) Provider {
	if p, ok := FindProvider(nameOrIP); ok {
		return *p
	}
	// Treat as raw IP
	return Provider{
		Name:    nameOrIP,
		Primary: nameOrIP,
	}
}
