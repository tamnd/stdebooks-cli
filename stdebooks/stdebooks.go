// Package stdebooks is the library behind the stdebooks command.
package stdebooks

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://standardebooks.org",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Standard Ebooks Atom feeds.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, url)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get: %w", lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// New fetches the newest Standard Ebooks books.
func (c *Client) New(ctx context.Context, limit int) ([]Book, error) {
	url := c.cfg.BaseURL + "/feeds/atom/new-releases"
	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}
	var feed atomFeed
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, fmt.Errorf("decode atom: %w", err)
	}
	books := make([]Book, 0, len(feed.Entries))
	for i, e := range feed.Entries {
		if limit > 0 && i >= limit {
			break
		}
		books = append(books, entryToBook(e, i+1))
	}
	return books, nil
}

// Blog fetches posts from the Standard Ebooks blog feed.
func (c *Client) Blog(ctx context.Context, limit int) ([]Post, error) {
	url := c.cfg.BaseURL + "/feeds/atom/blog"
	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}
	var feed atomFeed
	if err := xml.Unmarshal(raw, &feed); err != nil {
		return nil, fmt.Errorf("decode atom: %w", err)
	}
	posts := make([]Post, 0, len(feed.Entries))
	for i, e := range feed.Entries {
		if limit > 0 && i >= limit {
			break
		}
		posts = append(posts, entryToPost(e, i+1))
	}
	return posts, nil
}

func entryToBook(e atomEntry, rank int) Book {
	url := entryURL(e)
	pub := parseDate(e.Published)
	sum := truncate(e.Summary, 100)
	return Book{
		Rank:      rank,
		Title:     e.Title,
		Author:    e.Author.Name,
		Published: pub,
		Summary:   sum,
		URL:       url,
	}
}

func entryToPost(e atomEntry, rank int) Post {
	url := entryURL(e)
	pub := parseDate(e.Published)
	sum := truncate(e.Summary, 100)
	return Post{
		Rank:      rank,
		Title:     e.Title,
		Published: pub,
		Summary:   sum,
		URL:       url,
	}
}

func entryURL(e atomEntry) string {
	for _, l := range e.Links {
		if l.Rel == "alternate" {
			return l.Href
		}
	}
	if e.ID != "" {
		return e.ID
	}
	return ""
}

func parseDate(s string) string {
	if s == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.Format("2006-01-02")
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\n", " ")
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n-1]) + "..."
}
