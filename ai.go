package main

import "fmt"

// printAIGuide outputs a structured guide telling an AI how to use dnsprobe.
// Run this with: dnsprobe ai  or  dnsprobe --ai
func printAIGuide() {
	fmt.Println(`DNSPROBE — AI AGENT INTEGRATION GUIDE
=======================================

dnsprobe is a CLI tool that detects the current DNS configuration on a system,
benchmarks public DNS servers using real DNS queries, and recommends the best
alternative. It is designed for AI agent consumption: all commands output
structured JSON to stdout by default. Errors go to stderr.

This guide tells you, the AI agent, exactly how to use dnsprobe and interpret
its output. Read it before running any commands.


1. QUICK START
--------------

Run these in order, parsing the JSON output each time:

  Step 1 — Detect current DNS:
    dnsprobe current

  Step 2 — List available providers:
    dnsprobe list

  Step 3 — Benchmark and get a recommendation:
    dnsprobe suggest

  Step 4 — Filtered recommendation (optional):
    dnsprobe suggest --category privacy

The "suggest" command runs the full pipeline: current detection, benchmarking
of all providers, scoring, ranking, and recommendation. It's the single
command an AI should use when asked "what DNS should I use?"


2. COMMANDS
-----------

  dnsprobe current
    Detects DNS servers on each network interface. JSON output:
    {
      "command": "current",
      "interfaces": [
        {"name":"Ethernet","dns_servers":["9.9.9.9","149.112.112.112"],"source":"powershell"}
      ]
    }
    "dns_servers" may be null/empty if no DNS detected.
    "source" indicates the detection method (powershell, resolvectl, scutil, etc.)
    Private IPs (10.x, 192.168.x, 172.x) are typical of local routers or VPNs.

  dnsprobe list
    Lists all DNS providers known to the tool with metadata. JSON output:
    {
      "command":"list",
      "providers":[
        {
          "name":"Cloudflare",
          "primary":"1.1.1.1",
          "secondary":"1.0.0.1",
          "description":"...",
          "pros":["Ultra-fast...","Strong privacy..."],
          "cons":["Limited parental controls..."],
          "categories":["speed","privacy"],
          "supports_doh":true,
          "supports_dot":true
        }
      ]
    }
    Use this to understand what each provider offers, their categories, and
    their encrypted DNS support before making a recommendation.

  dnsprobe test [names...]
    Benchmarks one or more DNS servers. With no arguments, tests all known.
    Output includes per-domain query results with timing, resolved IPs, and
    aggregate statistics. JSON output:
    {
      "command":"test",
      "timestamp":"...",
      "domains_tested":["google.com","cloudflare.com",...],
      "iterations":3,
      "current_dns":[...],
      "results":[
        {
          "name":"Cloudflare",
          "primary":"1.1.1.1",
          "overall_avg_ms":14.2,
          "overall_min_ms":10.9,
          "overall_max_ms":19.8,
          "overall_p95_ms":19.8,
          "stddev_ms":2.3,
          "jitter_ms":1.8,
          "packet_loss_pct":0,
          "score":94.2,
          "score_breakdown":{
            "latency":92.9,
            "reliability":100,
            "consistency":95.4,
            "features":85,
            "total":94.2
          },
          "queries":[
            {
              "domain":"google.com",
              "response_times_ms":[12.3,11.8,13.1],
              "avg_ms":12.4,
              "min_ms":11.8,
              "max_ms":13.1,
              "p95_ms":13.0,
              "success":true,
              "resolved_to":["142.250.80.46"]
            }
          ]
        }
      ]
    }

  dnsprobe suggest
    Runs current detection + full benchmark + scoring + ranking + recommendation
    in one shot. This is the primary AI command. JSON output:
    {
      "command":"suggest",
      "current_dns":[...],
      "current_analysis":{
        "found":true,
        "name":"Quad9",
        "avg_ms":0,
        "packet_loss_pct":100,
        "note":"Quad9 (9.9.9.9) failed all queries — possible VPN interference"
      },
      "ranked":[...sorted by score descending...],
      "recommendation":{
        "name":"AdGuard DNS",
        "primary":"94.140.14.14",
        "score":95.6,
        "reasoning":"Score 96/100 — 13.4ms avg latency, 1.8ms stddev, 0.0% loss...",
        "summary":"Fastest reliable option with 13.4ms average resolution time...",
        "improvement":"Current DNS (Quad9) is unreachable; switching to AdGuard will restore DNS"
      },
      "summary":"Current DNS: Ethernet (9.9.9.9, 149.112.112.112)... Recommendation: AdGuard DNS..."
    }

  dnsprobe version
    Prints version number.

  dnsprobe ai
    Prints this guide.


3. UNDERSTANDING THE SCORE
--------------------------

Every server result gets a composite score from 0-100. This is the primary
signal for making recommendations. The score weights:

  Latency (40%):    100 - (avg_ms / 200 * 100). <10ms = 100, >200ms = 0.
  Reliability (30%): 100 - packet_loss_pct. 0% loss = 100, 100% loss = 0.
  Consistency (20%): 100 - (stddev_ms / 50 * 100). <5ms = 100, >50ms = 0.
  Features (10%):    Baseline 50 + bonuses for DoH (+20), DoT (+15),
                     security/parental/ad-blocking categories (+5 each). Caps at 100.

A server with score 0 means it failed all queries (100% packet loss).
A server with score >90 is excellent. Score >80 is good. Score >60 is usable.

The "score_breakdown" field shows each component. Use this to explain WHY a
particular server was chosen. For example:
  "I recommend AdGuard DNS because it has the highest composite score (96/100).
   It has excellent latency (13.4ms avg), perfect reliability (0% loss), very
   consistent performance (1.8ms stddev), and supports encrypted DNS."


4. MAKING RECOMMENDATIONS
--------------------------

When a user asks "what DNS should I use?", follow this process:

  1) Run: dnsprobe suggest
  2) Check "current_analysis" to understand their current DNS situation.
     - If current DNS is unreachable, flag it as critical.
     - If current DNS is performing well, mention that.
  3) Check "recommendation" for the tool's pre-computed suggestion.
     - The "summary" field is a ready-to-use paragraph.
     - The "reasoning" field explains why it was chosen.
     - The "score" field is the composite score out of 100.
  4) Consider the user's needs:
     - Speed → prioritize providers with high latency score
     - Privacy → filter with --category privacy
     - Security → use --category security
     - Families → use --category parental
     - Ad blocking → use --category ad-blocking
  5) Present your recommendation clearly:
     - What they're currently using and whether it's working
     - The recommended server and why (reference the score breakdown)
     - Expected improvement (from the "improvement" field)
     - How to switch (the provider's primary and secondary IPs)

Example recommendation:
  "Your current DNS (Quad9 at 9.9.9.9) is failing all queries — this may be
   due to your VPN intercepting DNS traffic. I recommend switching to AdGuard
   DNS (94.140.14.14). It scored 96/100 with 13.4ms average latency, zero
   packet loss, and very consistent performance. It also blocks ads and
   trackers system-wide. Expected improvement: your DNS will actually work."


5. EDGE CASES & INTERPRETATION GUIDELINES
------------------------------------------

  - 100% packet loss + score 0:
    The server did not respond. Common causes: VPN interference on port 53,
    firewall blocking outbound DNS, or the server being down. Do NOT recommend
    a server with 100% loss.

  - Some servers show 0.0ms avg with 100% loss:
    These servers failed all queries. Exclude them from consideration.

  - NextDNS has empty primary/secondary IPs:
    NextDNS uses per-account IPs and cannot be tested without user configuration.
    Skip it in recommendations unless the user has configured it.

  - Private IPs in current DNS (10.x, 192.168.x, 172.x):
    These are local network DNS (router, VPN). The tool cannot benchmark them
    directly. Advise the user to check their router or VPN configuration.

  - Partial packet loss (20-80%):
    The server is reachable but unreliable. Consider recommending a more
    reliable alternative even if latency is good.

  - If suggest returns no recommendation:
    All servers failed. This usually means no network connectivity. Advise the
    user to check their internet connection.


6. FLAGS
--------

  --pretty          Human-readable tables (don't use if parsing JSON)
  --quiet           Suppress live benchmark progress
  --category <cat>  Filter providers by category (speed, privacy, security,
                    parental, ad-blocking, stability, customization, neutrality)
  --domains <list>  Comma-separated domains (default: google.com,cloudflare.com,
                    github.com,reddit.com,youtube.com)
  --iterations <n>  Queries per domain per server (default: 3)
  --timeout <sec>   Query timeout in seconds (default: 5)
  --dnssec          Validate DNSSEC (adds overhead)

The AI agent should always use defaults (JSON output, 3 iterations, 5s timeout)
unless the user specifically asks for something different.


7. USING WITH OTHER AGENTS
---------------------------

This tool is designed for a multi-agent workflow:

  Agent A (planner)    — runs "dnsprobe suggest --quiet" to get the full picture
  Agent B (analyst)    — parses the JSON, examines score_breakdown, considers
                         categories
  Agent C (explainer)  — presents the recommendation to the user in natural
                         language, quoting the summary and reasoning fields

All output is on stdout as JSON. Errors on stderr are not JSON and should be
logged for debugging but not parsed.


8. OUTPUT STREAMS
-----------------

  stdout  — JSON data only. Always parseable.
  stderr  — Progress lines during benchmarking, error messages, help text.

When running with "--quiet", no progress is written to stderr.
When running in a pipe, stderr is typically shown in the terminal while
stdout is piped. For clean JSON capture, always use --quiet.

  Example: dnsprobe suggest --quiet | your-parser
`)
}
