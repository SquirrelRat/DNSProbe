package main

import (
	"sort"
	"strings"
	"time"
)

// runSuggest performs current DNS detection + full benchmark + recommendation.
func runSuggest(domains []string, iterations int, timeoutSec int, checkDNSSEC bool, quiet bool, categories []string) *SuggestOutput {
	// 1. Detect current DNS
	current := DetectCurrentDNS()

	// 2. Get providers (optionally filtered by category)
	providers := LoadProviders()
	if len(categories) > 0 {
		providers = filterByCategory(providers, categories)
		if len(providers) == 0 {
			providers = LoadProviders() // fallback to all
		}
	}

	totalJobs := len(providers) * len(domains)
	progress := makeProgress(providers, domains, iterations, totalJobs)
	if quiet {
		progress = nil
	}
	results := testServers(providers, domains, iterations, timeoutSec, checkDNSSEC, progress)

	// 3. Score all results and sort by score descending
	for i := range results {
		computeScore(&results[i])
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 4. Analyze current DNS
	currentAnalysis := computeCurrentAnalysis(current, results)

	// 5. Compute recommendation
	rec := computeRecommendation(results, CurrentOutput{
		Command:    "current",
		Interfaces: current,
	})

	// 6. Generate summary
	summary := generateSummary(current, currentAnalysis, results, rec)

	return &SuggestOutput{
		Command:         "suggest",
		CurrentDNS:      current,
		CurrentAnalysis: currentAnalysis,
		Ranked:          results,
		Recommendation:  rec,
		Summary:         summary,
	}
}

// runTest performs benchmark against specified providers (or all if none given).
func runTest(providerNames []string, domains []string, iterations int, timeoutSec int, checkDNSSEC bool, quiet bool, categories []string) TestOutput {
	current := DetectCurrentDNS()

	var providers []Provider
	if len(providerNames) > 0 {
		for _, name := range providerNames {
			providers = append(providers, ResolveProvider(name))
		}
	} else {
		providers = LoadProviders()
		if len(categories) > 0 {
			providers = filterByCategory(providers, categories)
		}
	}

	totalJobs := len(providers) * len(domains)
	progress := makeProgress(providers, domains, iterations, totalJobs)
	if quiet {
		progress = nil
	}
	results := testServers(providers, domains, iterations, timeoutSec, checkDNSSEC, progress)

	// Score results
	for i := range results {
		computeScore(&results[i])
	}

	return TestOutput{
		Command:       "test",
		Timestamp:     time.Now().UTC(),
		DomainsTested: domains,
		Iterations:    iterations,
		Results:       results,
		CurrentDNS:    current,
	}
}

// filterByCategory returns only providers matching at least one of the given categories.
func filterByCategory(providers []Provider, categories []string) []Provider {
	var filtered []Provider
	catSet := make(map[string]bool)
	for _, c := range categories {
		catSet[strings.ToLower(c)] = true
	}
	for _, p := range providers {
		for _, c := range p.Categories {
			if catSet[strings.ToLower(c)] {
				filtered = append(filtered, p)
				break
			}
		}
	}
	return filtered
}
