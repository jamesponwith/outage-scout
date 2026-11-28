package scout

import (
	"encoding/json"
	"flag"
	"os"
	"testing"
	"time"

	"github.com/jamesponwith/outage-scout/exa"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestDedupe(t *testing.T) {
	in := []Brief{
		{Dependency: "AWS DynamoDB", Title: "Increased error rates in US-EAST-1", Sources: []Source{{URL: "https://health.aws.amazon.com/x"}}},
		{Dependency: "Datadog", Title: "increased error rates in us-east-1!"},                                                              // same title
		{Dependency: "GitHub Actions", Title: "Runner delays", Sources: []Source{{URL: "http://www.health.aws.amazon.com/x/?authuser=1"}}}, // same URL
		{Dependency: "Cloudflare", Title: "Dashboard errors"},
	}
	out := Dedupe(in)
	if len(out) != 2 || out[0].Dependency != "AWS DynamoDB" || out[1].Dependency != "Cloudflare" {
		t.Fatalf("got %+v", out)
	}
}

func TestInWindow(t *testing.T) {
	since, _ := time.Parse("2006-01-02", "2026-11-01")
	out := InWindow([]Brief{{Title: "old", StartedAt: "2023-03-08T00:00:00Z"}, {Title: "new", StartedAt: "2026-11-25"}, {Title: "undated"}}, since)
	if len(out) != 2 || out[0].Title != "new" || out[1].Title != "undated" {
		t.Fatalf("%+v", out)
	}
}

func TestBriefsAndRenderGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/response.json")
	if err != nil {
		t.Fatal(err)
	}
	var resp exa.SearchResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatal(err)
	}
	briefs, err := Briefs(Dependency{Name: "AWS DynamoDB", Region: "us-east-1"}, &resp)
	if err != nil {
		t.Fatal(err)
	}
	got := Render("card-authorizations", briefs)
	if *update {
		os.WriteFile("testdata/digest.golden.md", []byte(got), 0o644)
	}
	want, _ := os.ReadFile("testdata/digest.golden.md")
	if got != string(want) {
		t.Fatalf("digest mismatch (go test ./scout -update to accept):\n%s", got)
	}
}
