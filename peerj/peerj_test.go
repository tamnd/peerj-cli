package peerj_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/peerj-cli/peerj"
)

func makePayload(title, doi string) []byte {
	payload := map[string]any{
		"message": map[string]any{
			"total-results": 1,
			"next-cursor":   "*",
			"items": []map[string]any{
				{
					"DOI":   doi,
					"title": []string{title},
					"author": []map[string]any{
						{"given": "Jane", "family": "Smith"},
						{"given": "Bob", "family": "Jones"},
					},
					"published": map[string]any{
						"date-parts": [][]int{{2026, 6, 12}},
					},
					"type":                   "journal-article",
					"container-title":        []string{"PeerJ Computer Science"},
					"is-referenced-by-count": 5,
				},
			},
		},
	}
	b, _ := json.Marshal(payload)
	return b
}

func TestRecent(t *testing.T) {
	b := makePayload("Test Paper Title", "10.7717/peerj-cs.9999")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := peerj.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := peerj.NewClient(cfg)
	papers, err := c.Recent(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 1 {
		t.Fatalf("got %d papers, want 1", len(papers))
	}
	p := papers[0]
	if p.Title != "Test Paper Title" {
		t.Errorf("title = %q, want %q", p.Title, "Test Paper Title")
	}
	if p.DOI != "10.7717/peerj-cs.9999" {
		t.Errorf("doi = %q, want %q", p.DOI, "10.7717/peerj-cs.9999")
	}
	if p.URL != "https://doi.org/10.7717/peerj-cs.9999" {
		t.Errorf("url = %q", p.URL)
	}
	if p.Journal != "PeerJ Computer Science" {
		t.Errorf("journal = %q", p.Journal)
	}
	if p.Published != "2026-06" {
		t.Errorf("published = %q, want %q", p.Published, "2026-06")
	}
	if p.Cited != 5 {
		t.Errorf("cited = %d, want 5", p.Cited)
	}
	if p.Rank != 1 {
		t.Errorf("rank = %d, want 1", p.Rank)
	}
}

func TestSearch(t *testing.T) {
	b := makePayload("Search Result Paper", "10.7717/peerj.1234")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		if q == "" {
			t.Error("query param missing from search request")
		}
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := peerj.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := peerj.NewClient(cfg)
	papers, err := c.Search(context.Background(), "machine learning", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 1 {
		t.Fatalf("got %d papers, want 1", len(papers))
	}
	if papers[0].Title != "Search Result Paper" {
		t.Errorf("title = %q", papers[0].Title)
	}
}

func TestRecentLimit(t *testing.T) {
	items := make([]map[string]any, 5)
	for i := range items {
		items[i] = map[string]any{
			"DOI":                    "10.7717/peerj.100" + string(rune('0'+i)),
			"title":                  []string{"Paper " + string(rune('A'+i))},
			"author":                 []map[string]any{{"given": "A", "family": "Author"}},
			"published":              map[string]any{"date-parts": [][]int{{2026, 1}}},
			"type":                   "journal-article",
			"container-title":        []string{"PeerJ"},
			"is-referenced-by-count": 0,
		}
	}
	payload := map[string]any{
		"message": map[string]any{
			"total-results": 5,
			"next-cursor":   "*",
			"items":         items,
		},
	}
	b, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := peerj.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := peerj.NewClient(cfg)
	papers, err := c.Recent(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 5 {
		t.Fatalf("got %d papers, want 5", len(papers))
	}
	for i, p := range papers {
		if p.Rank != i+1 {
			t.Errorf("papers[%d].Rank = %d, want %d", i, p.Rank, i+1)
		}
	}
}
