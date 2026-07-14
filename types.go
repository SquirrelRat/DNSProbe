package main

import "time"

// Provider represents a known public DNS provider with metadata.
type Provider struct {
	Name        string   `json:"name"`
	Primary     string   `json:"primary"`
	Secondary   string   `json:"secondary"`
	Description string   `json:"description"`
	Pros        []string `json:"pros"`
	Cons        []string `json:"cons"`
	Categories  []string `json:"categories"`
	SupportsDOH bool     `json:"supports_doh"`
	SupportsDOT bool     `json:"supports_dot"`
	DOHURL      string   `json:"doh_url,omitempty"`
	Website     string   `json:"website"`
}

// QueryResult holds benchmark data for a single domain against one server.
type QueryResult struct {
	Domain          string    `json:"domain"`
	ResponseTimesMs []float64 `json:"response_times_ms"`
	AvgMs           float64   `json:"avg_ms"`
	MinMs           float64   `json:"min_ms"`
	MaxMs           float64   `json:"max_ms"`
	P95Ms           float64   `json:"p95_ms"`
	Success         bool      `json:"success"`
	ResolvedTo      []string  `json:"resolved_to,omitempty"`
}

// ScoreBreakdown shows the components of the composite score.
type ScoreBreakdown struct {
	Latency    float64 `json:"latency"`
	Reliability float64 `json:"reliability"`
	Consistency float64 `json:"consistency"`
	Features   float64 `json:"features"`
	Total      float64 `json:"total"`
}

// ServerResult aggregates all query results for one DNS server.
type ServerResult struct {
	Name          string         `json:"name"`
	Primary       string         `json:"primary"`
	Queries       []QueryResult  `json:"queries"`
	OverallAvgMs  float64        `json:"overall_avg_ms"`
	OverallMinMs  float64        `json:"overall_min_ms"`
	OverallMaxMs  float64        `json:"overall_max_ms"`
	OverallP95Ms  float64        `json:"overall_p95_ms"`
	StdDevMs      float64        `json:"stddev_ms"`
	JitterMs      float64        `json:"jitter_ms"`
	PacketLossPct float64        `json:"packet_loss_pct"`
	Score         float64        `json:"score"`
	ScoreBreakdown *ScoreBreakdown `json:"score_breakdown,omitempty"`
	DNSSECValid   *bool          `json:"dnssec_valid,omitempty"`
}

// InterfaceDNS describes DNS configuration for one network interface.
type InterfaceDNS struct {
	Name       string   `json:"name"`
	DNSServers []string `json:"dns_servers"`
	Source     string   `json:"source"`
}

// CurrentOutput is the JSON structure for the "current" command.
type CurrentOutput struct {
	Command    string         `json:"command"`
	Interfaces []InterfaceDNS `json:"interfaces"`
}

// ListOutput is the JSON structure for the "list" command.
type ListOutput struct {
	Command   string     `json:"command"`
	Providers []Provider `json:"providers"`
}

// TestOutput is the JSON structure for the "test" command.
type TestOutput struct {
	Command        string         `json:"command"`
	Timestamp      time.Time      `json:"timestamp"`
	DomainsTested  []string       `json:"domains_tested"`
	Iterations     int            `json:"iterations"`
	Results        []ServerResult `json:"results"`
	CurrentDNS     []InterfaceDNS `json:"current_dns,omitempty"`
}

// CurrentDNSAnalysis describes how the current DNS performed in the benchmark.
type CurrentDNSAnalysis struct {
	Found        bool    `json:"found"`
	Name         string  `json:"name,omitempty"`
	AvgMs        float64 `json:"avg_ms,omitempty"`
	PacketLossPct float64 `json:"packet_loss_pct,omitempty"`
	Note         string  `json:"note,omitempty"`
}

// SuggestOutput is the JSON structure for the "suggest" command.
type SuggestOutput struct {
	Command       string              `json:"command"`
	CurrentDNS    []InterfaceDNS      `json:"current_dns"`
	CurrentAnalysis *CurrentDNSAnalysis `json:"current_analysis,omitempty"`
	Ranked        []ServerResult      `json:"ranked"`
	Recommendation *Recommendation    `json:"recommendation"`
	Summary       string              `json:"summary,omitempty"`
}

// Recommendation describes the suggested DNS server and why.
type Recommendation struct {
	Name       string `json:"name"`
	Primary    string `json:"primary"`
	Score      float64 `json:"score"`
	Reasoning  string `json:"reasoning"`
	Summary    string `json:"summary,omitempty"`
	Improvement string `json:"improvement,omitempty"`
}
