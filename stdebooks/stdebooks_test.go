package stdebooks_test

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/stdebooks-cli/stdebooks"
)

func atomPayload(entries []map[string]string) []byte {
	type link struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
	}
	type author struct {
		Name string `xml:"name"`
	}
	type entry struct {
		XMLName   xml.Name `xml:"entry"`
		Title     string   `xml:"title"`
		ID        string   `xml:"id"`
		Published string   `xml:"published"`
		Summary   string   `xml:"summary"`
		Author    author   `xml:"author"`
		Link      link     `xml:"link"`
	}
	type feed struct {
		XMLName xml.Name `xml:"feed"`
		Xmlns   string   `xml:"xmlns,attr"`
		Entries []entry  `xml:"entry"`
	}

	f := feed{Xmlns: "http://www.w3.org/2005/Atom"}
	for _, e := range entries {
		f.Entries = append(f.Entries, entry{
			Title:     e["title"],
			ID:        e["url"],
			Published: e["published"],
			Summary:   e["summary"],
			Author:    author{Name: e["author"]},
			Link:      link{Rel: "alternate", Href: e["url"]},
		})
	}
	b, _ := xml.Marshal(f)
	return b
}

func TestNew(t *testing.T) {
	payload := atomPayload([]map[string]string{
		{"title": "The Great Gatsby", "author": "F. Scott Fitzgerald", "url": "https://standardebooks.org/ebooks/f-scott-fitzgerald/the-great-gatsby", "published": "2026-01-01T00:00:00Z", "summary": "A classic novel"},
		{"title": "Pride and Prejudice", "author": "Jane Austen", "url": "https://standardebooks.org/ebooks/jane-austen/pride-and-prejudice", "published": "2026-01-02T00:00:00Z", "summary": "Another classic"},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := stdebooks.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := stdebooks.NewClient(cfg)
	books, err := c.New(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 2 {
		t.Fatalf("got %d books, want 2", len(books))
	}
	if books[0].Title != "The Great Gatsby" {
		t.Errorf("title = %q, want The Great Gatsby", books[0].Title)
	}
	if books[0].Author != "F. Scott Fitzgerald" {
		t.Errorf("author = %q", books[0].Author)
	}
	if books[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", books[0].Rank)
	}
}

func TestNewLimit(t *testing.T) {
	entries := make([]map[string]string, 5)
	for i := range entries {
		entries[i] = map[string]string{"title": "Book", "url": "https://example.com", "published": "2026-01-01T00:00:00Z", "summary": "sum", "author": "A"}
	}
	payload := atomPayload(entries)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := stdebooks.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := stdebooks.NewClient(cfg)
	books, err := c.New(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 3 {
		t.Fatalf("got %d books, want 3 (limit applied)", len(books))
	}
}

func TestBlog(t *testing.T) {
	payload := atomPayload([]map[string]string{
		{"title": "Blog Post One", "author": "", "url": "https://standardebooks.org/blog/1", "published": "2026-05-01T00:00:00Z", "summary": "First post"},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := stdebooks.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := stdebooks.NewClient(cfg)
	posts, err := c.Blog(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
	if posts[0].Title != "Blog Post One" {
		t.Errorf("title = %q", posts[0].Title)
	}
}
