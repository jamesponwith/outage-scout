// Package exa is a small typed client for the Exa /search endpoint, written from
// https://exa.ai/docs/exa-spec.yaml. It adds what a production caller needs:
// bounded retries, a hard request/dollar budget, and per-call structured logs.
package exa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

var ErrBudget = errors.New("exa: run budget exhausted")

type Contents struct {
	Highlights bool `json:"highlights,omitempty"`
}

type SearchRequest struct {
	Query              string         `json:"query"`
	Type               string         `json:"type,omitempty"`
	NumResults         int            `json:"numResults,omitempty"`
	Objective          string         `json:"objective,omitempty"`
	StartPublishedDate string         `json:"startPublishedDate,omitempty"`
	EndPublishedDate   string         `json:"endPublishedDate,omitempty"`
	IncludeDomains     []string       `json:"includeDomains,omitempty"`
	Contents           *Contents      `json:"contents,omitempty"`
	OutputSchema       map[string]any `json:"outputSchema,omitempty"`
	SystemPrompt       string         `json:"systemPrompt,omitempty"`
}

type Result struct {
	URL           string   `json:"url"`
	Title         string   `json:"title"`
	PublishedDate string   `json:"publishedDate"`
	Highlights    []string `json:"highlights"`
}

type Citation struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type Grounding struct {
	Field      string     `json:"field"`
	Citations  []Citation `json:"citations"`
	Confidence string     `json:"confidence"`
}

type SearchResponse struct {
	RequestID   string   `json:"requestId"`
	Results     []Result `json:"results"`
	CostDollars struct {
		Total float64 `json:"total"`
	} `json:"costDollars"`
	Output *struct {
		Content   json.RawMessage `json:"content"`
		Grounding []Grounding     `json:"grounding"`
	} `json:"output"`
	Latency time.Duration `json:"-"` // client-side, including retries
}

type Client struct {
	Key        string
	BaseURL    string        // default https://api.exa.ai
	HTTP       *http.Client  // default http.DefaultClient
	Timeout    time.Duration // per attempt, default 60s
	MaxRetries int           // default 3
	Backoff    time.Duration // base for exponential backoff, default 500ms
	BudgetUSD  float64       // hard stop; 0 = unlimited
	MaxCalls   int           // hard stop; 0 = unlimited
	Log        *slog.Logger

	mu        sync.Mutex
	calls     int
	spent     float64
	latencies []time.Duration
}

// Pre-call estimates from https://exa.ai/docs/admin/pricing.md (<=10 results).
// The real cost from costDollars.total replaces the estimate once the call returns.
var estimate = map[string]float64{"lite": 0.004, "auto": 0.007, "": 0.007, "deep-lite": 0.012, "deep": 0.012}

func (c *Client) reserve(typ string) (float64, error) {
	est, ok := estimate[typ]
	if !ok {
		est = 0.015
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if (c.MaxCalls > 0 && c.calls >= c.MaxCalls) || (c.BudgetUSD > 0 && c.spent+est > c.BudgetUSD) {
		return 0, fmt.Errorf("%w (calls=%d spent=$%.4f)", ErrBudget, c.calls, c.spent)
	}
	c.calls++
	c.spent += est
	return est, nil
}

func (c *Client) settle(est, actual float64, lat time.Duration, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !ok { // failed calls are refunded but still count toward MaxCalls
		c.spent -= est
		return
	}
	c.spent += actual - est
	c.latencies = append(c.latencies, lat)
}

func (c *Client) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	est, err := c.reserve(req.Type)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	var out SearchResponse
	err = c.do(ctx, "/search", req, &out)
	out.Latency = time.Since(start)
	cost := out.CostDollars.Total
	if cost == 0 {
		cost = est
	}
	c.settle(est, cost, out.Latency, err == nil)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

type statusError struct {
	code       int
	body       string
	retryAfter time.Duration
}

func (e *statusError) Error() string { return fmt.Sprintf("exa: HTTP %d: %s", e.code, e.body) }

func retryable(err error) bool {
	var se *statusError
	if errors.As(err, &se) {
		return se.code == 429 || se.code >= 500
	}
	return !errors.Is(err, context.Canceled) // network errors and per-attempt timeouts
}

func (c *Client) do(ctx context.Context, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	retries, backoff := c.MaxRetries, c.Backoff
	if retries == 0 {
		retries = 3
	}
	if backoff == 0 {
		backoff = 500 * time.Millisecond
	}
	for attempt := 0; ; attempt++ {
		err = c.attempt(ctx, path, body, out, attempt)
		if err == nil || attempt >= retries || !retryable(err) || ctx.Err() != nil {
			return err
		}
		wait := time.Duration(rand.Int64N(int64(backoff) << attempt)) // full jitter
		if se, ok := err.(*statusError); ok && se.retryAfter > 0 {
			wait = se.retryAfter
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (c *Client) attempt(ctx context.Context, path string, body []byte, out any, attempt int) error {
	base, hc, timeout := c.BaseURL, c.HTTP, c.Timeout
	if base == "" {
		base = "https://api.exa.ai"
	}
	if hc == nil {
		hc = http.DefaultClient
	}
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.Key)
	start := time.Now()
	resp, err := hc.Do(req)
	if err != nil {
		c.log().Warn("exa call", "path", path, "attempt", attempt, "err", err)
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var meta struct {
		RequestID   string `json:"requestId"`
		CostDollars struct {
			Total float64 `json:"total"`
		} `json:"costDollars"`
	}
	_ = json.Unmarshal(raw, &meta)
	if meta.RequestID == "" {
		meta.RequestID = resp.Header.Get("x-request-id")
	}
	c.log().Info("exa call", "path", path, "attempt", attempt, "status", resp.StatusCode,
		"requestId", meta.RequestID, "latency_ms", time.Since(start).Milliseconds(), "cost", meta.CostDollars.Total)
	if resp.StatusCode != http.StatusOK {
		se := &statusError{code: resp.StatusCode, body: string(raw)}
		if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			se.retryAfter = time.Duration(s) * time.Second
		}
		return se
	}
	return json.Unmarshal(raw, out)
}

func (c *Client) log() *slog.Logger {
	if c.Log == nil {
		return slog.Default()
	}
	return c.Log
}

type Stats struct {
	Calls    int
	SpentUSD float64
	P50, P95 time.Duration
}

func (c *Client) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Stats{Calls: c.calls, SpentUSD: c.spent, P50: Percentile(c.latencies, 50), P95: Percentile(c.latencies, 95)}
}

// Percentile is nearest-rank; fine for the tens-to-hundreds of samples a run produces.
func Percentile(d []time.Duration, p int) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := slices.Clone(d)
	slices.Sort(s)
	i := (p*len(s) + 99) / 100
	return s[max(i-1, 0)]
}
