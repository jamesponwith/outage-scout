// outage-scout finds outages, incidents, and security advisories affecting a service's
// dependencies using Exa search, and measures how well different query strategies retrieve them.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/jamesponwith/outage-scout/eval"
	"github.com/jamesponwith/outage-scout/exa"
	"github.com/jamesponwith/outage-scout/scout"
)

const usage = `usage:
  outage-scout scan --manifest manifest.yaml [--since 168h] [--json]
  outage-scout eval --golden eval/golden.yaml [--out eval/report.md] [--only 1,3]

Needs EXA_API_KEY. Logs (one JSON line per Exa call, with requestId) go to stderr.`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	manifest := fs.String("manifest", "manifest.yaml", "dependency manifest")
	since := fs.Duration("since", 7*24*time.Hour, "scan: look back this far")
	asJSON := fs.Bool("json", false, "scan: print briefs as JSON instead of Markdown")
	golden := fs.String("golden", "eval/golden.yaml", "eval: golden incident set")
	out := fs.String("out", "eval/report.md", "eval: report path")
	only := fs.String("only", "", "eval: comma-separated strategy numbers to run (default all)")
	budget := fs.Float64("budget", 3.00, "hard stop on estimated spend, USD")
	maxCalls := fs.Int("max-calls", 500, "hard stop on Exa calls")
	parallel := fs.Int("parallel", 4, "concurrent Exa calls")
	fs.Parse(os.Args[2:])

	key := os.Getenv("EXA_API_KEY")
	if key == "" {
		fatal("EXA_API_KEY is not set")
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	c := &exa.Client{Key: key, BudgetUSD: *budget, MaxCalls: *maxCalls}

	switch cmd {
	case "scan":
		m, err := scout.LoadManifest(*manifest)
		if err != nil {
			fatal(err)
		}
		briefs := scout.Scan(ctx, c, m, time.Now().Add(-*since), *parallel)
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(briefs)
		} else {
			fmt.Print(scout.Render(m.Service, briefs))
		}
	case "eval":
		g, err := eval.LoadGolden(*golden)
		if err != nil {
			fatal(err)
		}
		strategies := pick(eval.Strategies, *only)
		res := eval.Run(ctx, c, g, strategies, *parallel)
		report := eval.Report(g, strategies, res)
		if err := os.WriteFile(*out, []byte(report), 0o644); err != nil {
			fatal(err)
		}
		fmt.Print(report)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	s := c.Stats()
	slog.Info("run summary", "calls", s.Calls, "spent_usd", fmt.Sprintf("%.4f", s.SpentUSD),
		"p50_ms", s.P50.Milliseconds(), "p95_ms", s.P95.Milliseconds())
}

func pick(all []eval.Strategy, only string) []eval.Strategy {
	if only == "" {
		return all
	}
	var out []eval.Strategy
	var n int
	for _, f := range strings.Split(only, ",") {
		if _, err := fmt.Sscan(f, &n); err != nil || n < 1 || n > len(all) {
			fatal("bad --only value: " + f)
		}
		out = append(out, all[n-1])
	}
	return out
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, "outage-scout:", v)
	os.Exit(1)
}
