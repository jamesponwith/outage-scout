// Package scout turns a dependency manifest into cited incident briefs using Exa search.
package scout

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jamesponwith/outage-scout/exa"
	"gopkg.in/yaml.v3"
)

type Dependency struct {
	Name   string `yaml:"name"`
	Region string `yaml:"region"`
}

type Manifest struct {
	Service      string       `yaml:"service"`
	Dependencies []Dependency `yaml:"dependencies"`
}

func LoadManifest(path string) (*Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &m, nil
}

type Source struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Published string `json:"published,omitempty"`
}

type Brief struct {
	Dependency      string   `json:"dependency"`
	Title           string   `json:"title"`
	Status          string   `json:"status"`   // ongoing | resolved | advisory
	Severity        string   `json:"severity"` // high | medium | low
	AffectsManifest bool     `json:"affects_manifest"`
	StartedAt       string   `json:"started_at"`
	Summary         string   `json:"summary"`
	Sources         []Source `json:"sources"`
}

// IncidentSchema is the outputSchema sent to Exa. Exa caps object schemas at 10
// properties in total, so this stays at 7; sources come from output.grounding.
var IncidentSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"incidents": map[string]any{
			"type":     "array",
			"maxItems": 5,
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":     map[string]any{"type": "string"},
					"status":    map[string]any{"type": "string", "description": "one of: ongoing, resolved, advisory"},
					"severity":  map[string]any{"type": "string", "description": "one of: high, medium, low (customer impact)"},
					"startedAt": map[string]any{"type": "string", "description": "ISO 8601 UTC start time, or date if time unknown"},
					"summary":   map[string]any{"type": "string", "description": "two sentences: what failed and the impact"},
				},
				"required": []string{"title", "status", "severity", "startedAt", "summary"},
			},
		},
	},
	"required": []string{"incidents"},
}

func scanRequest(d Dependency, since time.Time) exa.SearchRequest {
	// The prefix is Exa's recommended steer toward primary sources (build-with-exa skill).
	q := "Prefer a specific primary or official answer page. " + d.Name + " outage, service disruption, or security advisory"
	if d.Region != "" {
		q += " in " + d.Region
	}
	return exa.SearchRequest{
		Query:              q,
		Type:               "auto",
		StartPublishedDate: since.UTC().Format(time.RFC3339),
		Objective: "Rank official status pages, vendor postmortems, and security advisories about incidents affecting " +
			d.Name + " first; exclude generic how-to articles and uptime-monitor marketing pages. Pull the start time, status, and customer impact.",
		Contents:     &exa.Contents{Highlights: true},
		OutputSchema: IncidentSchema,
		SystemPrompt: "Include only incidents that affected " + d.Name + " itself. Fill startedAt from the page; " +
			"if the page gives no start time, use its publication date. Never guess a field; omit an incident you cannot support from a page.",
	}
}

// Scan runs one search per dependency, at most `parallel` at a time, and returns deduped briefs.
// Per-dependency failures are logged and skipped so one bad call doesn't sink the run.
func Scan(ctx context.Context, c *exa.Client, m *Manifest, since time.Time, parallel int) []Brief {
	var (
		mu  sync.Mutex
		all []Brief
		wg  sync.WaitGroup
		sem = make(chan struct{}, max(parallel, 1))
	)
	for _, d := range m.Dependencies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			resp, err := c.Search(ctx, scanRequest(d, since))
			if err != nil {
				slog.Error("scan dependency", "dependency", d.Name, "err", err)
				return
			}
			b, err := Briefs(d, resp)
			if err != nil {
				slog.Error("parse briefs", "dependency", d.Name, "requestId", resp.RequestID, "err", err)
			}
			kept := InWindow(b, since)
			slog.Info("dependency briefs", "dependency", d.Name, "requestId", resp.RequestID,
				"returned", len(b), "kept", len(kept), "results", len(resp.Results))
			mu.Lock()
			all = append(all, kept...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	return Dedupe(all)
}

// InWindow drops briefs whose incident started before `since`. startPublishedDate filters by page
// publication date, so a recap article published this week about a 2023 outage still comes back.
// Briefs with no parseable start date are kept.
func InWindow(in []Brief, since time.Time) []Brief {
	var out []Brief
	cutoff := since.UTC().Format("2006-01-02")
	for _, b := range in {
		if len(b.StartedAt) < 10 || b.StartedAt[:10] >= cutoff { // ISO dates compare lexically
			out = append(out, b)
		}
	}
	return out
}

var groundingIdx = regexp.MustCompile(`^incidents\[(\d+)\]`)

// Briefs maps Exa's structured output (plus grounding citations) onto Brief.
func Briefs(d Dependency, resp *exa.SearchResponse) ([]Brief, error) {
	if resp.Output == nil || len(resp.Output.Content) == 0 {
		return nil, nil
	}
	var content struct {
		Incidents []struct {
			Title, Status, Severity, StartedAt, Summary string
		}
	}
	if err := json.Unmarshal(resp.Output.Content, &content); err != nil {
		return nil, err
	}
	published := map[string]string{}
	for _, r := range resp.Results {
		published[r.URL] = r.PublishedDate
	}
	cites := map[int][]Source{}
	seen := map[string]bool{}
	for _, g := range resp.Output.Grounding {
		m := groundingIdx.FindStringSubmatch(g.Field)
		if m == nil {
			continue
		}
		var i int
		fmt.Sscan(m[1], &i)
		for _, c := range g.Citations {
			if k := fmt.Sprint(i, normURL(c.URL)); !seen[k] {
				seen[k] = true
				cites[i] = append(cites[i], Source{URL: c.URL, Title: c.Title, Published: published[c.URL]})
			}
		}
	}
	var out []Brief
	for i, in := range content.Incidents {
		b := Brief{
			Dependency: d.Name,
			Title:      in.Title,
			Status:     strings.ToLower(strings.TrimSpace(in.Status)),
			Severity:   strings.ToLower(strings.TrimSpace(in.Severity)),
			StartedAt:  in.StartedAt,
			Summary:    in.Summary,
			Sources:    cites[i],
		}
		// ponytail: substring region match; a region alias table (us-east-1 = "N. Virginia") if misses show up.
		text := strings.ToLower(b.Title + " " + b.Summary)
		b.AffectsManifest = d.Region == "" || strings.Contains(text, strings.ToLower(d.Region))
		out = append(out, b)
	}
	return out, nil
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func normTitle(s string) string {
	return strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(s), " "), " ")
}

// normURL drops scheme, www., trailing slash, fragment, and query params except `id` (cve.org record ids).
// Tracking params (?authuser=1, affiliate tags) otherwise make the same page look different.
func normURL(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Host == "" {
		return strings.ToLower(s)
	}
	k := strings.TrimPrefix(strings.ToLower(u.Host), "www.") + strings.TrimSuffix(strings.ToLower(u.Path), "/")
	if id := u.Query().Get("id"); id != "" {
		k += "?id=" + strings.ToLower(id)
	}
	return k
}

// NormURL is exported for the eval harness.
func NormURL(s string) string { return normURL(s) }

// Dedupe drops a brief when its normalized title or any source URL was already seen.
// The same incident often surfaces under several dependencies (AWS outage → Datadog, GitHub).
func Dedupe(in []Brief) []Brief {
	seen := map[string]bool{}
	var out []Brief
	for _, b := range in {
		keys := []string{"t:" + normTitle(b.Title)}
		for _, s := range b.Sources {
			keys = append(keys, "u:"+normURL(s.URL))
		}
		dup := false
		for _, k := range keys {
			dup = dup || seen[k]
		}
		for _, k := range keys {
			seen[k] = true
		}
		if !dup {
			out = append(out, b)
		}
	}
	return out
}

var sevRank = map[string]int{"high": 0, "medium": 1, "low": 2}

func Render(service string, briefs []Brief) string {
	sort.SliceStable(briefs, func(i, j int) bool {
		if briefs[i].AffectsManifest != briefs[j].AffectsManifest {
			return briefs[i].AffectsManifest
		}
		ri, ok := sevRank[briefs[i].Severity]
		if !ok {
			ri = 3
		}
		rj, ok := sevRank[briefs[j].Severity]
		if !ok {
			rj = 3
		}
		return ri < rj
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# Incident digest: %s\n\n", service)
	if len(briefs) == 0 {
		b.WriteString("No incidents found.\n")
		return b.String()
	}
	for _, x := range briefs {
		affects := "yes"
		if !x.AffectsManifest {
			affects = "no (different region)"
		}
		fmt.Fprintf(&b, "## [%s] %s: %s\n\n", strings.ToUpper(x.Severity), x.Dependency, x.Title)
		fmt.Fprintf(&b, "- Status: %s, started %s\n- Affects us: %s\n\n%s\n\n", x.Status, x.StartedAt, affects, x.Summary)
		for _, s := range x.Sources {
			pub := ""
			if s.Published != "" {
				pub = " (" + s.Published[:min(10, len(s.Published))] + ")"
			}
			fmt.Fprintf(&b, "- [%s](%s)%s\n", s.Title, s.URL, pub)
		}
		b.WriteString("\n")
	}
	return b.String()
}
