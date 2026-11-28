package exa

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(url string) *Client {
	return &Client{Key: "k", BaseURL: url, Backoff: time.Millisecond, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func TestRetriesThen429Succeeds(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch n.Add(1) {
		case 1:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
		case 2:
			w.WriteHeader(503)
		default:
			io.WriteString(w, `{"requestId":"r1","results":[{"url":"https://x"}],"costDollars":{"total":0.005}}`)
		}
	}))
	defer srv.Close()
	c := testClient(srv.URL)
	resp, err := c.Search(context.Background(), SearchRequest{Query: "q", Type: "auto"})
	if err != nil || resp.RequestID != "r1" || n.Load() != 3 {
		t.Fatalf("err=%v resp=%+v attempts=%d", err, resp, n.Load())
	}
	if s := c.Stats(); s.Calls != 1 || s.SpentUSD != 0.005 {
		t.Fatalf("stats %+v", s)
	}
}

func TestNoRetryOn400AndGivesUpAfterMax(t *testing.T) {
	for code, want := range map[int]int32{400: 1, 500: 4} {
		var n atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n.Add(1)
			w.WriteHeader(code)
		}))
		c := testClient(srv.URL)
		if _, err := c.Search(context.Background(), SearchRequest{Query: "q"}); err == nil || n.Load() != want {
			t.Errorf("code %d: err=%v attempts=%d want %d", code, err, n.Load(), want)
		}
		if s := c.Stats(); s.SpentUSD != 0 {
			t.Errorf("code %d: failed call not refunded: %+v", code, s)
		}
		srv.Close()
	}
}

func TestBudgetHardStop(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		io.WriteString(w, `{"results":[],"costDollars":{"total":0.007}}`)
	}))
	defer srv.Close()
	c := testClient(srv.URL)
	c.BudgetUSD = 0.02 // room for two auto calls (0.014), not a third (0.021)
	var err error
	for i := 0; i < 5 && err == nil; i++ {
		_, err = c.Search(context.Background(), SearchRequest{Query: "q", Type: "auto"})
	}
	if !errors.Is(err, ErrBudget) || n.Load() != 2 {
		t.Fatalf("err=%v calls=%d", err, n.Load())
	}

	c = testClient(srv.URL)
	c.MaxCalls = 1
	c.Search(context.Background(), SearchRequest{Query: "q"})
	if _, err := c.Search(context.Background(), SearchRequest{Query: "q"}); !errors.Is(err, ErrBudget) {
		t.Fatalf("MaxCalls not enforced: %v", err)
	}
}
