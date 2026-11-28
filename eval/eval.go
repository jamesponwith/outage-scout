// Package eval measures retrieval quality of Exa query strategies against a hand-built golden set.
package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jamesponwith/outage-scout/exa"
	"github.com/jamesponwith/outage-scout/scout"
	"gopkg.in/yaml.v3"
)

type Incident struct {
	ID         string   `yaml:"id"`
	Dependency string   `yaml:"dependency"`
	Kind       string   `yaml:"kind"` // outage | security
	Date       string   `yaml:"date"`
	Match      []string `yaml:"match"`
	URLs       []string `yaml:"urls"`
}

func (in Incident) day() time.Time { t, _ := time.Parse("2006-01-02", in.Date); return t }

func LoadGolden(path string) ([]Incident, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var g []Incident
	if err := yaml.Unmarshal(b, &g); err != nil {
		return nil, err
	}
	for _, in := range g {
		if in.day().IsZero() || len(in.URLs) == 0 {
			return nil, fmt.Errorf("%s: bad date %q or no urls", in.ID, in.Date)
		}
	}
	return g, nil
}

type Strategy struct {
	Name  string
	Build func(Incident) exa.SearchRequest
}

func what(in Incident) string {
	if in.Kind == "security" {
		return "security incident or vulnerability advisory"
	}
	return "outage"
}

func keyword(in Incident) string {
	return fmt.Sprintf("%s %s %s", in.Dependency, what(in), in.day().Format("January 2006"))
}

func natural(in Incident) string {
	return fmt.Sprintf("Official postmortem, status page report, or advisory about the %s %s on %s",
		in.Dependency, what(in), in.day().Format("January 2, 2006"))
}

func objective(in Incident) string {
	return "Rank the vendor's own postmortem, status-page incident, or the NVD/CVE record for this specific " + in.Dependency +
		" incident first. Exclude news recaps, uptime-monitor marketing pages, and incidents on other dates. Pull the start time."
}

// dated restricts to pages published from 2 days before to 45 days after the incident:
// postmortems usually land within days, but some take weeks.
func dated(r exa.SearchRequest, in Incident) exa.SearchRequest {
	r.StartPublishedDate = in.day().AddDate(0, 0, -2).Format(time.RFC3339)
	r.EndPublishedDate = in.day().AddDate(0, 0, 45).Format(time.RFC3339)
	return r
}

const dateRule = "Describe only the incident the query names, not other incidents for the same vendor. " +
	"startedAt is the day it began (or the advisory's publication day) as stated on the page; leave it empty if no page states it."

var dateSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"title":     map[string]any{"type": "string"},
		"startedAt": map[string]any{"type": "string", "description": "ISO 8601 UTC date the incident started or the advisory was published"},
	},
	"required": []string{"title", "startedAt"},
}

func req(q, typ string) exa.SearchRequest {
	return exa.SearchRequest{Query: q, Type: typ, Contents: &exa.Contents{Highlights: true}} // numResults defaults to 10
}

var Strategies = []Strategy{
	{"lite / keyword", func(in Incident) exa.SearchRequest { return req(keyword(in), "lite") }},
	{"lite / keyword + dates", func(in Incident) exa.SearchRequest { return dated(req(keyword(in), "lite"), in) }},
	{"auto / natural language", func(in Incident) exa.SearchRequest { return req(natural(in), "auto") }},
	{"auto / NL + objective", func(in Incident) exa.SearchRequest {
		r := req(natural(in), "auto")
		r.Objective = objective(in)
		return r
	}},
	{"auto / NL + dates", func(in Incident) exa.SearchRequest { return dated(req(natural(in), "auto"), in) }},
	{"auto / official prefix + objective", func(in Incident) exa.SearchRequest {
		r := req("Prefer a specific primary or official answer page. "+natural(in), "auto")
		r.Objective = objective(in)
		return r
	}},
	{"auto / NL + objective + schema", func(in Incident) exa.SearchRequest {
		r := req(natural(in), "auto")
		r.Objective, r.OutputSchema, r.SystemPrompt = objective(in), dateSchema, dateRule
		return r
	}},
	{"deep / NL + objective + schema", func(in Incident) exa.SearchRequest {
		r := req(natural(in), "deep")
		r.Objective, r.OutputSchema, r.SystemPrompt = objective(in), dateSchema, dateRule
		return r
	}},
}

type Outcome struct {
	Hit      bool  // any canonical URL in top 10
	Rank     int   // 1-based rank of first canonical hit, 0 if none
	OnTopic  int   // results judged on-topic by the rubric
	Returned int   // results returned
	DateOK   *bool // schema strategies only
	Latency  time.Duration
	Cost     float64
	Err      string
}

// Judge scores one response. Rubric for "on-topic" (precision@10): the result names the dependency
// (title, URL, or highlights contain a `match` word) AND, when Exa reports a published date, it falls
// between 3 days before and 60 days after the incident.
// ponytail: keyword rubric, not a human or LLM judge; swap in an LLM judge if this disagrees with spot checks.
func Judge(in Incident, resp *exa.SearchResponse) Outcome {
	o := Outcome{Returned: len(resp.Results), Latency: resp.Latency, Cost: resp.CostDollars.Total}
	canon := map[string]bool{}
	for _, u := range in.URLs {
		canon[scout.NormURL(u)] = true
	}
	lo, hi := in.day().AddDate(0, 0, -3), in.day().AddDate(0, 0, 60)
	for i, r := range resp.Results {
		if i >= 10 {
			break
		}
		if canon[scout.NormURL(r.URL)] && !o.Hit {
			o.Hit, o.Rank = true, i+1
		}
		text := strings.ToLower(r.Title + " " + r.URL + " " + strings.Join(r.Highlights, " "))
		named := false
		for _, m := range in.Match {
			named = named || strings.Contains(text, strings.ToLower(m))
		}
		inWindow := true
		if p, err := time.Parse(time.RFC3339, r.PublishedDate); err == nil {
			inWindow = !p.Before(lo) && !p.After(hi)
		}
		if named && inWindow {
			o.OnTopic++
		}
	}
	if resp.Output != nil && len(resp.Output.Content) > 0 {
		var c struct{ StartedAt string }
		ok := false
		if json.Unmarshal(resp.Output.Content, &c) == nil && len(c.StartedAt) >= 10 {
			if d, err := time.Parse("2006-01-02", c.StartedAt[:10]); err == nil {
				diff := d.Sub(in.day())
				ok = diff >= -24*time.Hour && diff <= 24*time.Hour
			}
		}
		o.DateOK = &ok
	}
	return o
}

// Run executes every strategy against every incident, `parallel` calls at a time.
// Results are indexed [strategy][incident].
func Run(ctx context.Context, c *exa.Client, golden []Incident, strategies []Strategy, parallel int) [][]Outcome {
	out := make([][]Outcome, len(strategies))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(parallel, 1))
	for si, s := range strategies {
		out[si] = make([]Outcome, len(golden))
		for ii, in := range golden {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				resp, err := c.Search(ctx, s.Build(in))
				if err != nil {
					slog.Error("eval call", "strategy", s.Name, "incident", in.ID, "err", err)
					out[si][ii] = Outcome{Err: err.Error()}
					return
				}
				out[si][ii] = Judge(in, resp)
			}()
		}
	}
	wg.Wait()
	return out
}

func Report(golden []Incident, strategies []Strategy, res [][]Outcome) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Retrieval eval: %d incidents x %d strategies\n\n", len(golden), len(strategies))
	fmt.Fprintf(&b, "Generated %s by `outage-scout eval`. ", time.Now().UTC().Format("2006-01-02 15:04 MST"))
	// ponytail: live web only; add contents.snapshotAsOf per incident once on a paid plan (Snapshot isn't on Starter).
	b.WriteString("Live web, not pinned with Exa Snapshot (not on the Starter plan), so pages that moved or " +
		"were re-dated since the incident count against recall.\n\n")
	b.WriteString("| Strategy | Recall@10 | MRR | Precision@10 | Start date ±1d | p50 | p95 | $/query | Errors |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
	for si, s := range strategies {
		var hits, onTopic, returned, dateN, dateOK, errs int
		var rr, cost float64
		var lats []time.Duration
		for _, o := range res[si] {
			if o.Err != "" {
				errs++
				continue
			}
			if o.Hit {
				hits++
				rr += 1 / float64(o.Rank)
			}
			onTopic += o.OnTopic
			returned += o.Returned
			cost += o.Cost
			lats = append(lats, o.Latency)
			if o.DateOK != nil {
				dateN++
				if *o.DateOK {
					dateOK++
				}
			}
		}
		n := len(lats)
		date := "n/a"
		if dateN > 0 {
			date = fmt.Sprintf("%d/%d", dateOK, dateN)
		}
		fmt.Fprintf(&b, "| %s | %d/%d (%.0f%%) | %.2f | %.0f%% | %s | %.1fs | %.1fs | $%.4f | %d |\n",
			s.Name, hits, n, pct(hits, n), div(rr, n), pct(onTopic, returned), date,
			exa.Percentile(lats, 50).Seconds(), exa.Percentile(lats, 95).Seconds(), div(cost, n), errs)
	}
	b.WriteString("\nRecall@10: share of incidents with a canonical source (vendor postmortem, status page, or NVD/CVE record) " +
		"in the top 10. MRR: mean reciprocal rank of that source. Precision@10: share of returned results that name the " +
		"dependency and, when dated, were published from 3 days before to 60 days after the incident (keyword rubric, " +
		"see `eval.Judge`). Latency is client-side, including retries. Cost is Exa's `costDollars.total`.\n\n")

	b.WriteString("## Per-incident rank of the canonical source (- = not in top 10)\n\n| Incident |")
	for si := range strategies {
		fmt.Fprintf(&b, " S%d |", si+1)
	}
	b.WriteString("\n|---|")
	for range strategies {
		b.WriteString("---|")
	}
	b.WriteString("\n")
	for ii, in := range golden {
		fmt.Fprintf(&b, "| %s |", in.ID)
		for si := range strategies {
			cell := "-"
			switch o := res[si][ii]; {
			case o.Err != "":
				cell = "err"
			case o.Hit:
				cell = fmt.Sprint(o.Rank)
			}
			fmt.Fprintf(&b, " %s |", cell)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	for si, s := range strategies {
		fmt.Fprintf(&b, "S%d = %s. ", si+1, s.Name)
	}
	b.WriteString("\n")
	return b.String()
}

func pct(a, b int) float64 { return div(float64(a)*100, b) }
func div(a float64, b int) float64 {
	if b == 0 {
		return 0
	}
	return a / float64(b)
}
