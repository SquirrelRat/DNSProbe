package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

// OutputJSON writes indented JSON to stdout.
func OutputJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(os.Stderr, "error encoding output: %v\n", err)
		os.Exit(1)
	}
}

// OutputPretty renders output as human-readable tables.
func OutputPretty(w io.Writer, cmd string, data interface{}) {
	switch cmd {
	case "current":
		out := data.(*CurrentOutput)
		printCurrentPretty(w, out)
	case "list":
		out := data.(*ListOutput)
		printListPretty(w, out)
	case "test":
		out := data.(*TestOutput)
		printTestPretty(w, out)
	case "suggest":
		out := data.(*SuggestOutput)
		printSuggestPretty(w, out)
	default:
		OutputJSON(data)
	}
}

func printCurrentPretty(w io.Writer, out *CurrentOutput) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintf(tw, "Interface\tDNS Servers\tSource\n")
	fmt.Fprintf(tw, "---------\t------------\t------\n")
	for _, iface := range out.Interfaces {
		dns := strings.Join(iface.DNSServers, ", ")
		if dns == "" {
			dns = "(none detected)"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", iface.Name, dns, iface.Source)
	}
	tw.Flush()
}

func printListPretty(w io.Writer, out *ListOutput) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintf(tw, "Name\tPrimary\tSecondary\tCategories\n")
	fmt.Fprintf(tw, "----\t-------\t---------\t----------\n")
	for _, p := range out.Providers {
		cat := strings.Join(p.Categories, ", ")
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", p.Name, p.Primary, p.Secondary, cat)
	}
	tw.Flush()

	fmt.Fprintln(w)
	for _, p := range out.Providers {
		fmt.Fprintf(w, "\n=== %s ===\n", p.Name)
		fmt.Fprintf(w, "  DNS: %s", p.Primary)
		if p.Secondary != "" {
			fmt.Fprintf(w, ", %s", p.Secondary)
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "  %s\n", p.Description)
		fmt.Fprintf(w, "  Pros: %s\n", strings.Join(p.Pros, ", "))
		fmt.Fprintf(w, "  Cons: %s\n", strings.Join(p.Cons, ", "))
		fmt.Fprintf(w, "  Categories: %s\n", strings.Join(p.Categories, ", "))
	}
}

func printTestPretty(w io.Writer, out *TestOutput) {
	if len(out.CurrentDNS) > 0 {
		fmt.Fprintf(w, "Current DNS:\n")
		for _, iface := range out.CurrentDNS {
			dns := strings.Join(iface.DNSServers, ", ")
			if dns == "" {
				dns = "(none detected)"
			}
			fmt.Fprintf(w, "  %s: %s\n", iface.Name, dns)
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintf(w, "Domains tested: %s\n", strings.Join(out.DomainsTested, ", "))
	fmt.Fprintf(w, "Iterations per domain: %d\n", out.Iterations)
	fmt.Fprintln(w)

	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintf(tw, "Server\tScore\tAvg\tMin\tMax\tP95\tStdDev\tLoss\tStatus\n")
	fmt.Fprintf(tw, "------\t-----\t---\t---\t---\t---\t------\t----\t------\n")

	sorted := make([]ServerResult, len(out.Results))
	copy(sorted, out.Results)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].OverallAvgMs < sorted[j].OverallAvgMs
	})

	for _, r := range sorted {
		loss := fmt.Sprintf("%.1f%%", r.PacketLossPct)
		status := "✓"
		if r.PacketLossPct > 20 {
			status = "✗"
		} else if r.PacketLossPct > 5 {
			status = "⚠"
		}
		avg := fmt.Sprintf("%.1fms", r.OverallAvgMs)
		min := fmt.Sprintf("%.1fms", r.OverallMinMs)
		max := fmt.Sprintf("%.1fms", r.OverallMaxMs)
		p95 := fmt.Sprintf("%.1fms", r.OverallP95Ms)
		sd := fmt.Sprintf("%.1fms", r.StdDevMs)
		score := fmt.Sprintf("%.0f", r.Score)
		if r.Score == 0 && r.PacketLossPct >= 100 {
			score = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.Name, score, avg, min, max, p95, sd, loss, status)
	}
	tw.Flush()
}

func printSuggestPretty(w io.Writer, out *SuggestOutput) {
	fmt.Fprintf(w, "=== Current DNS ===\n")
	for _, iface := range out.CurrentDNS {
		dns := strings.Join(iface.DNSServers, ", ")
		if dns == "" {
			dns = "(none detected)"
		}
		fmt.Fprintf(w, "  %s: %s\n", iface.Name, dns)
	}

	if out.CurrentAnalysis != nil {
		fmt.Fprintf(w, "  → Analysis: %s\n", out.CurrentAnalysis.Note)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "=== Benchmark Results (sorted by score) ===\n")
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintf(tw, "Server\tScore\tAvg\tMin\tMax\tStdDev\tLoss\tStatus\n")
	fmt.Fprintf(tw, "------\t-----\t---\t---\t---\t------\t----\t------\n")
	for _, r := range out.Ranked {
		loss := fmt.Sprintf("%.1f%%", r.PacketLossPct)
		status := "✓"
		if r.PacketLossPct > 20 {
			status = "✗"
		} else if r.PacketLossPct > 5 {
			status = "⚠"
		}
		avg := fmt.Sprintf("%.1fms", r.OverallAvgMs)
		min := fmt.Sprintf("%.1fms", r.OverallMinMs)
		max := fmt.Sprintf("%.1fms", r.OverallMaxMs)
		sd := fmt.Sprintf("%.1fms", r.StdDevMs)
		score := fmt.Sprintf("%.0f", r.Score)
		if r.Score == 0 && r.PacketLossPct >= 100 {
			score = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.Name, score, avg, min, max, sd, loss, status)
	}
	tw.Flush()

	if out.Recommendation != nil {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "=== Recommendation ===\n")
		fmt.Fprintf(w, "  Switch to: %s (%s) — Score: %.0f/100\n", out.Recommendation.Name, out.Recommendation.Primary, out.Recommendation.Score)
		fmt.Fprintf(w, "  Why: %s\n", out.Recommendation.Reasoning)
		if out.Recommendation.Improvement != "" {
			fmt.Fprintf(w, "  Improvement: %s\n", out.Recommendation.Improvement)
		}
	}

	if out.Summary != "" {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "=== Summary ===\n")
		fmt.Fprintf(w, "  %s\n", out.Summary)
	}
}

// ── Score computation ──────────────────────────────────────────────

// computeScore assigns a 0-100 composite score to a ServerResult.
// Weights: latency 40%, reliability 30%, consistency 20%, features 10%.
func computeScore(sr *ServerResult) {
	// Dead server — score 0
	if sr.PacketLossPct >= 100 {
		sr.Score = 0
		return
	}

	// Latency score: lower is better. <10ms = 100, >200ms = 0
	latScore := 100.0 - (sr.OverallAvgMs / 200.0 * 100.0)
	if latScore < 0 {
		latScore = 0
	}

	// Reliability score: 100 minus packet loss %
	relScore := 100.0 - sr.PacketLossPct
	if relScore < 0 {
		relScore = 0
	}

	// Consistency score: lower stddev is better. <5ms = 100, >50ms = 0
	conScore := 100.0 - (sr.StdDevMs / 50.0 * 100.0)
	if conScore < 0 {
		conScore = 0
	}

	// Features score: bonus for extra capabilities (DoH, DoT, DNSSEC)
	featScore := 50.0 // baseline
	if p, ok := FindProvider(sr.Name); ok {
		if p.SupportsDOH {
			featScore += 20
		}
		if p.SupportsDOT {
			featScore += 15
		}
		// Bonus for security/phishing filtering
		for _, c := range p.Categories {
			switch c {
			case "security", "parental", "ad-blocking":
				featScore += 5
			}
		}
	}
	if featScore > 100 {
		featScore = 100
	}

	total := latScore*0.40 + relScore*0.30 + conScore*0.20 + featScore*0.10
	if total > 100 {
		total = 100
	}

	sr.Score = math.Round(total*10) / 10
	sr.ScoreBreakdown = &ScoreBreakdown{
		Latency:     math.Round(latScore*10) / 10,
		Reliability: math.Round(relScore*10) / 10,
		Consistency: math.Round(conScore*10) / 10,
		Features:    math.Round(featScore*10) / 10,
		Total:       sr.Score,
	}
}

// ── Current DNS analysis ───────────────────────────────────────────

// computeCurrentAnalysis checks how the system's current DNS performed.
func computeCurrentAnalysis(current []InterfaceDNS, results []ServerResult) *CurrentDNSAnalysis {
	for _, iface := range current {
		for _, dnsIP := range iface.DNSServers {
			// Skip local/private IPs
			if isPrivateIP(dnsIP) {
				continue
			}
			// Look for this IP in test results
			for _, r := range results {
				if r.Primary == dnsIP {
					analysis := &CurrentDNSAnalysis{
						Found:         true,
						Name:          r.Name,
						AvgMs:         r.OverallAvgMs,
						PacketLossPct: r.PacketLossPct,
					}
					if r.PacketLossPct >= 100 {
						analysis.Note = fmt.Sprintf("%s (%s) failed all queries — possible firewall or VPN interference on port 53", r.Name, dnsIP)
					} else {
						analysis.Note = fmt.Sprintf("%s (%s) — %.1fms avg, %.1f%% loss, score %.0f/100", r.Name, dnsIP, r.OverallAvgMs, r.PacketLossPct, r.Score)
					}
					return analysis
				}
			}
			// IP wasn't in our test list (maybe a local/VPN DNS)
			return &CurrentDNSAnalysis{
				Found: false,
				Note:  fmt.Sprintf("%s is not in the known provider list — may be your ISP's DNS or a local/VPN resolver", dnsIP),
			}
		}
	}
	return &CurrentDNSAnalysis{
		Found: false,
		Note:  "No external DNS servers detected",
	}
}

func isPrivateIP(ip string) bool {
	return strings.HasPrefix(ip, "10.") ||
		strings.HasPrefix(ip, "192.168.") ||
		strings.HasPrefix(ip, "172.") ||
		ip == "127.0.0.1" ||
		ip == "::1"
}

// ── Summary generation ─────────────────────────────────────────────

// generateSummary creates a concise plaintext paragraph for AI consumption.
func generateSummary(current []InterfaceDNS, analysis *CurrentDNSAnalysis, ranked []ServerResult, rec *Recommendation) string {
	var b strings.Builder

	// Current DNS
	var currentDescs []string
	for _, iface := range current {
		dns := strings.Join(iface.DNSServers, ", ")
		if dns == "" {
			dns = "none"
		}
		currentDescs = append(currentDescs, fmt.Sprintf("%s (%s)", iface.Name, dns))
	}
	b.WriteString(fmt.Sprintf("Current DNS: %s. ", strings.Join(currentDescs, "; ")))

	if analysis != nil {
		b.WriteString(fmt.Sprintf("%s. ", analysis.Note))
	}

	// Top performers
	var topDesc []string
	count := 0
	for _, r := range ranked {
		if r.PacketLossPct < 100 && r.OverallAvgMs > 0 && count < 3 {
			topDesc = append(topDesc, fmt.Sprintf("%s: %.1fms (score %.0f)", r.Name, r.OverallAvgMs, r.Score))
			count++
		}
	}
	if len(topDesc) > 0 {
		b.WriteString(fmt.Sprintf("Top performers: %s. ", strings.Join(topDesc, ", ")))
	}

	// Dead servers
	var dead []string
	for _, r := range ranked {
		if r.PacketLossPct >= 100 {
			dead = append(dead, r.Name)
		}
	}
	if len(dead) > 0 {
		b.WriteString(fmt.Sprintf("Unreachable: %s. ", strings.Join(dead, ", ")))
	}

	// Recommendation
	if rec != nil {
		b.WriteString(fmt.Sprintf("Recommendation: %s (%s) with score %.0f/100. %s", rec.Name, rec.Primary, rec.Score, rec.Summary))
	}

	return b.String()
}

// ── Recommendation ─────────────────────────────────────────────────

// computeRecommendation generates a recommendation from test results and current DNS.
func computeRecommendation(results []ServerResult, current CurrentOutput) *Recommendation {
	if len(results) == 0 {
		return nil
	}

	// Score all results first
	for i := range results {
		computeScore(&results[i])
	}

	// Sort by score descending (best first)
	sorted := make([]ServerResult, len(results))
	copy(sorted, results)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Score > sorted[j].Score
	})

	// Pick best reliable server (score > 0)
	var best *ServerResult
	for i := range sorted {
		if sorted[i].Score > 0 {
			best = &sorted[i]
			break
		}
	}
	if best == nil {
		return nil
	}

	// Compare with current DNS
	var currentAvg float64
	var currentName string
	for _, iface := range current.Interfaces {
		for _, dns := range iface.DNSServers {
			if isPrivateIP(dns) {
				continue
			}
			for _, r := range results {
				if r.Primary == dns {
					currentAvg = r.OverallAvgMs
					currentName = r.Name
				}
			}
		}
	}

	// If current DNS is already the best, say so
	if currentName == best.Name {
		reasoning := fmt.Sprintf("Your current DNS (%s) is already the best option with a score of %.0f/100 and average latency of %.1fms.",
			best.Name, best.Score, best.OverallAvgMs)
		return &Recommendation{
			Name:      best.Name,
			Primary:   best.Primary,
			Score:     best.Score,
			Reasoning: reasoning,
			Summary:   fmt.Sprintf("Stick with your current DNS. No improvement needed."),
		}
	}

	// Build reasoning from score breakdown
	reasoning := fmt.Sprintf("Score %.0f/100 — %.1fms avg latency, %.1fms stddev, %.1f%% loss. ",
		best.Score, best.OverallAvgMs, best.StdDevMs, best.PacketLossPct)

	if p, ok := FindProvider(best.Name); ok {
		cats := strings.Join(p.Categories, ", ")
		reasoning += fmt.Sprintf("Categories: %s. %s", cats, p.Description)
	}

	summaryParts := []string{
		fmt.Sprintf("Fastest reliable option with %.1fms average resolution time", best.OverallAvgMs),
	}
	if best.StdDevMs < 5 {
		summaryParts = append(summaryParts, "very consistent performance")
	}
	if best.PacketLossPct == 0 {
		summaryParts = append(summaryParts, "zero packet loss")
	}

	improvement := ""
	if currentAvg > 0 {
		pct := ((currentAvg - best.OverallAvgMs) / currentAvg) * 100
		if pct > 1 {
			improvement = fmt.Sprintf("Expected %.0f%% faster resolution (%.1fms → %.1fms)", pct, currentAvg, best.OverallAvgMs)
			summaryParts = append(summaryParts, fmt.Sprintf("%.0f%% faster than current DNS", pct))
		}
	} else if currentName != "" {
		improvement = fmt.Sprintf("Current DNS (%s) is unreachable; switching to %s will restore DNS resolution", currentName, best.Name)
		summaryParts = append(summaryParts, "current DNS is unreachable")
	}

	rec := &Recommendation{
		Name:       best.Name,
		Primary:    best.Primary,
		Score:      best.Score,
		Reasoning:  reasoning,
		Summary:    strings.Join(summaryParts, "; ") + ".",
		Improvement: improvement,
	}

	return rec
}
