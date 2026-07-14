package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/miekg/dns"
)

// Default test domains.
var defaultDomains = []string{
	"google.com",
	"cloudflare.com",
	"github.com",
	"reddit.com",
	"youtube.com",
}

// ProgressFn is called for each completed query during testing.
type ProgressFn func(serverName, domain string, success bool, elapsedMs float64, done, total int)

// testServers benchmarks a list of providers against the given domains.
// progress is called for each completed query. Pass nil to skip.
func testServers(providers []Provider, domains []string, iterations int, timeoutSec int, checkDNSSEC bool, progress ProgressFn) []ServerResult {
	if len(domains) == 0 {
		domains = defaultDomains
	}
	if iterations < 1 {
		iterations = 3
	}
	if timeoutSec < 1 {
		timeoutSec = 5
	}

	timeout := time.Duration(timeoutSec) * time.Second

	type job struct {
		provider Provider
		domain   string
	}

	// progressResult wraps a QueryResult with progress metadata so the
	// main goroutine can report progress synchronously.
	type progressResult struct {
		providerName string
		providerIP   string
		domain       string
		qr           QueryResult
	}

	totalJobs := len(providers) * len(domains)
	jobs := make(chan job, totalJobs)
	resultsChan := make(chan progressResult, totalJobs)

	var wg sync.WaitGroup
	numWorkers := len(providers)
	if numWorkers > 10 {
		numWorkers = 10
	}
	if numWorkers < 1 {
		numWorkers = 1
	}

	// Worker pool — no progress reporting here, just send results
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				qr := queryDomain(j.provider.Primary, j.domain, iterations, timeout, checkDNSSEC)
				resultsChan <- progressResult{
					providerName: j.provider.Name,
					providerIP:   j.provider.Primary,
					domain:       j.domain,
					qr:           qr,
				}
			}
		}()
	}

	// Send jobs
	for _, p := range providers {
		for _, d := range domains {
			jobs <- job{provider: p, domain: d}
		}
	}
	close(jobs)

	// Close results when all workers done
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results — progress called from main goroutine
	type serverData struct {
		queries []QueryResult
	}
	serverMap := make(map[string]*serverData)
	completed := 0

	for r := range resultsChan {
		completed++

		// Report progress synchronously from the main goroutine
		if progress != nil {
			lastMs := 0.0
			if len(r.qr.ResponseTimesMs) > 0 {
				lastMs = r.qr.ResponseTimesMs[len(r.qr.ResponseTimesMs)-1]
			}
			progress(r.providerName, r.domain, r.qr.Success, lastMs, completed, totalJobs)
		}

		if _, ok := serverMap[r.providerName]; !ok {
			serverMap[r.providerName] = &serverData{}
		}
		serverMap[r.providerName].queries = append(serverMap[r.providerName].queries, r.qr)
	}

	// Build results
	var results []ServerResult
	for _, p := range providers {
		data, ok := serverMap[p.Name]
		if !ok {
			continue
		}

		sr := ServerResult{
			Name:    p.Name,
			Primary: p.Primary,
			Queries: data.queries,
		}

		var allTimes []float64
		var totalSuccess, totalQueries int
		for _, q := range data.queries {
			totalQueries++
			if q.Success {
				totalSuccess++
			}
			for _, t := range q.ResponseTimesMs {
				if t > 0 {
					allTimes = append(allTimes, t)
				}
			}
		}

		if len(allTimes) > 0 {
			sort.Float64s(allTimes)
			sr.OverallMinMs = allTimes[0]
			sr.OverallMaxMs = allTimes[len(allTimes)-1]

			var sum float64
			for _, t := range allTimes {
				sum += t
			}
			avg := sum / float64(len(allTimes))
			sr.OverallAvgMs = avg

			// Standard deviation
			var varianceSum float64
			for _, t := range allTimes {
				d := t - avg
				varianceSum += d * d
			}
			sr.StdDevMs = math.Sqrt(varianceSum / float64(len(allTimes)))

			// Jitter: average of absolute differences between consecutive samples
			if len(allTimes) > 1 {
				var jitterSum float64
				for i := 1; i < len(allTimes); i++ {
					jitterSum += math.Abs(allTimes[i] - allTimes[i-1])
				}
				sr.JitterMs = jitterSum / float64(len(allTimes)-1)
			}

			p95Idx := int(math.Ceil(float64(len(allTimes))*0.95)) - 1
			if p95Idx < 0 {
				p95Idx = 0
			}
			if p95Idx >= len(allTimes) {
				p95Idx = len(allTimes) - 1
			}
			sr.OverallP95Ms = allTimes[p95Idx]
		}

		if totalQueries > 0 {
			sr.PacketLossPct = 100.0 * float64(totalQueries-totalSuccess) / float64(totalQueries)
		}

		results = append(results, sr)
	}

	return results
}

// queryDomain performs multiple DNS A-record lookups against a nameserver and returns aggregated results.
func queryDomain(nameserver, domain string, iterations int, timeout time.Duration, checkDNSSEC bool) QueryResult {
	qr := QueryResult{
		Domain: domain,
	}

	c := new(dns.Client)
	c.ReadTimeout = timeout
	c.DialTimeout = timeout

	var allTimes []float64
	var resolvedIPs []string

	for i := 0; i < iterations; i++ {
		m := new(dns.Msg)
		m.SetQuestion(dns.Fqdn(domain), dns.TypeA)
		if checkDNSSEC {
			m.SetEdns0(4096, true)
		}

		start := time.Now()
		r, _, err := c.Exchange(m, nameserver+":53")
		elapsed := time.Since(start)

		if err != nil {
			continue
		}

		qr.Success = true
		allTimes = append(allTimes, float64(elapsed.Microseconds())/1000.0)

		for _, ans := range r.Answer {
			if a, ok := ans.(*dns.A); ok {
				ip := a.A.String()
				found := false
				for _, existing := range resolvedIPs {
					if existing == ip {
						found = true
						break
					}
				}
				if !found {
					resolvedIPs = append(resolvedIPs, ip)
				}
			}
		}

		if checkDNSSEC && i == 0 {
			_ = r.MsgHdr.AuthenticatedData
		}
	}

	qr.ResponseTimesMs = allTimes

	if len(allTimes) > 0 {
		sort.Float64s(allTimes)
		qr.MinMs = allTimes[0]
		qr.MaxMs = allTimes[len(allTimes)-1]

		var sum float64
		for _, t := range allTimes {
			sum += t
		}
		qr.AvgMs = sum / float64(len(allTimes))

		p95Idx := int(math.Ceil(float64(len(allTimes))*0.95)) - 1
		if p95Idx < 0 {
			p95Idx = 0
		}
		if p95Idx >= len(allTimes) {
			p95Idx = len(allTimes) - 1
		}
		qr.P95Ms = allTimes[p95Idx]
	}

	if len(resolvedIPs) > 0 {
		qr.ResolvedTo = resolvedIPs
	}

	return qr
}

// makeProgress creates a ProgressFn that writes live progress to stderr.
// Every completed query prints a line. Since the ProgressFn is called from
// the main goroutine (not workers), all progress prints before the function returns.
func makeProgress(providers []Provider, domains []string, iterations int, total int) ProgressFn {
	start := time.Now()
	headerPrinted := false

	return func(serverName, domain string, success bool, elapsedMs float64, done, total int) {
		if !headerPrinted {
			fmt.Fprintf(os.Stderr, "  Benchmark: %d servers × %d domains × %d iterations = %d queries\n",
				len(providers), len(domains), iterations, total)
			headerPrinted = true
		}
		elapsed := time.Since(start).Round(time.Millisecond)

		status := "✓"
		if !success {
			status = "✗"
		}
		pct := float64(done) / float64(total) * 100
		fmt.Fprintf(os.Stderr, "  [%d/%d] %3.0f%% — %s ↦ %s %s (%5.1fms) [%v elapsed]\n",
			done, total, pct, serverName, domain, status, elapsedMs, elapsed)
	}
}
