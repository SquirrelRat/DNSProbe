# dnsprobe

CLI tool that detects current DNS servers, benchmarks public resolvers with real DNS queries, and recommends the best option. Designed for AI agent consumption — all commands output JSON.

## Commands

```
dnsprobe current    # Show current DNS servers on each interface
dnsprobe list       # List known providers with descriptions
dnsprobe test       # Benchmark all providers (or specific ones)
dnsprobe suggest    # Current + test + score + recommend
dnsprobe ai         # Print AI agent integration guide
dnsprobe version    # Print version
```

## Flags

```
--pretty        Human-readable tables instead of JSON
--quiet         Suppress benchmark progress output
--category      Filter providers by category: speed, privacy, security, parental, ad-blocking
--domains       Comma-separated domains to test
--iterations    Queries per domain per server (default: 3)
--timeout       Query timeout in seconds (default: 5)
--dnssec        Enable DNSSEC validation check
```

## Quick start

```
dnsprobe suggest
```

Runs the full pipeline: detect your current DNS → benchmark all 15 providers → score them 0-100 → rank → recommend.

JSON output includes a `summary` field with a ready-to-use recommendation paragraph.

```
dnsprobe suggest --category privacy --pretty
```

Same thing, but only tests privacy-focused providers and shows a table.

## How scoring works

Each server gets a composite 0-100 score:

- Latency (40%) — lower average response time is better
- Reliability (30%) — lower packet loss is better
- Consistency (20%) — lower standard deviation is better
- Features (10%) — bonus for DoH/DoT support and security categories

The `score_breakdown` field in the JSON output shows each component.

## Build

```
go build -o dnsprobe
```

Single binary, no runtime dependencies. Works on Windows, Linux, macOS.

## Providers

15 public DNS providers are embedded in the binary. Each has a description, pros/cons list, and category tags. Run `dnsprobe list --pretty` to see them all.

## AI agents

Run `dnsprobe ai` for a full integration guide covering output format, edge cases, and recommendation workflow.
