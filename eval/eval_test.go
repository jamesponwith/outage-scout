package eval

import (
	"encoding/json"
	"testing"

	"github.com/jamesponwith/outage-scout/exa"
)

func TestGoldenLoads(t *testing.T) {
	g, err := LoadGolden("golden.yaml")
	if err != nil || len(g) < 25 {
		t.Fatalf("n=%d err=%v", len(g), err)
	}
}

func TestJudge(t *testing.T) {
	in := Incident{ID: "x", Dependency: "Cloudflare", Date: "2025-11-18", Match: []string{"cloudflare"},
		URLs: []string{"https://blog.cloudflare.com/18-november-2025-outage/"}}
	resp := &exa.SearchResponse{Results: []exa.Result{
		{URL: "https://news.example.com/a", Title: "Cloudflare down", PublishedDate: "2025-11-18T12:00:00.000Z"},       // on-topic
		{URL: "http://blog.cloudflare.com/18-November-2025-outage", Title: "Cloudflare outage"},                        // canonical, undated
		{URL: "https://news.example.com/b", Title: "Cloudflare down again", PublishedDate: "2024-01-01T00:00:00.000Z"}, // wrong window
		{URL: "https://news.example.com/c", Title: "AWS outage"},                                                       // wrong dependency
	}}
	resp.Output = &struct {
		Content   json.RawMessage `json:"content"`
		Grounding []exa.Grounding `json:"grounding"`
	}{Content: json.RawMessage(`{"startedAt":"2025-11-19T01:00:00Z"}`)}

	o := Judge(in, resp)
	if !o.Hit || o.Rank != 2 || o.OnTopic != 2 || o.Returned != 4 || o.DateOK == nil || !*o.DateOK {
		t.Fatalf("%+v", o)
	}
}
