package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	cmd := os.Args[1]

	switch cmd {
	case "current":
		cmdCurrent()
	case "list":
		cmdList()
	case "test":
		cmdTest()
	case "suggest":
		cmdSuggest()
	case "ai", "--ai":
		printAIGuide()
	case "version", "--version", "-v":
		cmdVersion()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `dnsprobe v%s — DNS analysis tool for AI agents

Usage:
  dnsprobe current              Detect current DNS servers
  dnsprobe list                 List known DNS providers
  dnsprobe test [names...]      Benchmark DNS servers (all if no names given)
  dnsprobe suggest              Detect current + benchmark + recommend
  dnsprobe ai                   AI agent integration guide
  dnsprobe version              Print version

Flags (use before subcommand, e.g. "dnsprobe --pretty test"):
  --pretty              Human-readable table output instead of JSON
  --quiet               Suppress progress output during benchmarks
  --color               Force ANSI color output
  --category <cat>      Filter by provider category (speed, privacy, security, parental, ad-blocking, stability, customization, neutrality)
  --domains <list>      Comma-separated domains to test (default: google.com,cloudflare.com,github.com,reddit.com,youtube.com)
  --iterations <n>      Queries per domain per server (default: 3)
  --timeout <sec>       Query timeout in seconds (default: 5)
  --dnssec              Enable DNSSEC validation check

Examples:
  dnsprobe current
  dnsprobe list --pretty
  dnsprobe test Cloudflare Google --pretty
  dnsprobe test --domains "example.com,amazon.com"
  dnsprobe suggest --pretty
  dnsprobe suggest --category privacy --pretty
  dnsprobe ai                     AI agent integration guide
`, version)
}

func parseGlobalFlags() (pretty bool, quiet bool, color bool, domains []string, iterations int, timeoutSec int, checkDNSSEC bool, categories []string) {
	args := os.Args[2:]
	quiet = false
	pretty = false
	color = false
	iterations = 3
	timeoutSec = 5
	domains = defaultDomains
	checkDNSSEC = false
	categories = nil

	var remainingArgs []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--pretty":
			pretty = true
		case arg == "--quiet":
			quiet = true
		case arg == "--color":
			color = true
		case arg == "--dnssec":
			checkDNSSEC = true
		case arg == "--category" || arg == "--category=":
			if strings.HasPrefix(arg, "--category=") {
				categories = strings.Split(strings.TrimPrefix(arg, "--category="), ",")
			} else if i+1 < len(args) {
				i++
				categories = strings.Split(args[i], ",")
			}
		case arg == "--domains" || arg == "--domains=":
			if strings.HasPrefix(arg, "--domains=") {
				domains = strings.Split(strings.TrimPrefix(arg, "--domains="), ",")
			} else if i+1 < len(args) {
				i++
				domains = strings.Split(args[i], ",")
			}
		case arg == "--iterations" || arg == "--iterations=":
			if strings.HasPrefix(arg, "--iterations=") {
				if v, err := strconv.Atoi(strings.TrimPrefix(arg, "--iterations=")); err == nil {
					iterations = v
				}
			} else if i+1 < len(args) {
				i++
				if v, err := strconv.Atoi(args[i]); err == nil {
					iterations = v
				}
			}
		case arg == "--timeout" || arg == "--timeout=":
			if strings.HasPrefix(arg, "--timeout=") {
				if v, err := strconv.Atoi(strings.TrimPrefix(arg, "--timeout=")); err == nil {
					timeoutSec = v
				}
			} else if i+1 < len(args) {
				i++
				if v, err := strconv.Atoi(args[i]); err == nil {
					timeoutSec = v
				}
			}
		default:
			remainingArgs = append(remainingArgs, arg)
		}
	}

	os.Args = append([]string{os.Args[0], os.Args[1]}, remainingArgs...)
	return
}

func cmdCurrent() {
	pretty, _, color, _, _, _, _, _ := parseGlobalFlags()
	_ = color

	interfaces := DetectCurrentDNS()
	output := &CurrentOutput{
		Command:    "current",
		Interfaces: interfaces,
	}

	if pretty {
		OutputPretty(os.Stdout, "current", output)
	} else {
		OutputJSON(output)
	}
}

func cmdList() {
	pretty, _, color, _, _, _, _, _ := parseGlobalFlags()
	_ = color

	providers := LoadProviders()
	output := &ListOutput{
		Command:   "list",
		Providers: providers,
	}

	if pretty {
		OutputPretty(os.Stdout, "list", output)
	} else {
		OutputJSON(output)
	}
}

func cmdTest() {
	pretty, quiet, color, domains, iterations, timeoutSec, checkDNSSEC, categories := parseGlobalFlags()
	_ = color

	providerNames := os.Args[2:]

	output := runTest(providerNames, domains, iterations, timeoutSec, checkDNSSEC, quiet, categories)

	if pretty {
		OutputPretty(os.Stdout, "test", &output)
	} else {
		OutputJSON(output)
	}
}

func cmdSuggest() {
	pretty, quiet, color, domains, iterations, timeoutSec, checkDNSSEC, categories := parseGlobalFlags()
	_ = color

	output := runSuggest(domains, iterations, timeoutSec, checkDNSSEC, quiet, categories)

	if pretty {
		OutputPretty(os.Stdout, "suggest", output)
	} else {
		OutputJSON(output)
	}
}

func cmdVersion() {
	fmt.Println(version)
}
