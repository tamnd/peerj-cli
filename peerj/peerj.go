// Package peerj is the library behind the peerj command: the HTTP client,
// request shaping, and the typed data models for PeerJ academic papers
// via the CrossRef API.
//
// The Client fetches papers from CrossRef member 4443 (PeerJ). No
// authentication is required. It sets a real User-Agent, paces requests,
// and retries transient 429/5xx errors with exponential backoff.
package peerj

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// DefaultUserAgent identifies the client to CrossRef.
const DefaultUserAgent = "peerj-cli/dev (mailto:tamnd@liteio.dev; +https://github.com/tamnd/peerj-cli)"

// crossRefMember is the CrossRef member ID for PeerJ.
const crossRefMember = 4443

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
		BaseURL:   "https://api.crossref.org",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the CrossRef API for PeerJ papers.
type Client struct {
	cfg        Config
	httpClient *http.Client
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// Recent fetches the most recently published PeerJ papers.
func (c *Client) Recent(ctx context.Context, limit int) ([]Paper, error) {
	u := fmt.Sprintf(
		"%s/members/%d/works?rows=%d&sort=published&order=desc",
		c.cfg.BaseURL, crossRefMember, limit,
	)
	return c.fetch(ctx, u)
}

// Search fetches PeerJ papers matching the given query.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Paper, error) {
	u := fmt.Sprintf(
		"%s/members/%d/works?rows=%d&sort=published&order=desc&query=%s",
		c.cfg.BaseURL, crossRefMember, limit, url.QueryEscape(query),
	)
	return c.fetch(ctx, u)
}

func (c *Client) fetch(ctx context.Context, u string) ([]Paper, error) {
	raw, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp wireResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	papers := make([]Paper, 0, len(resp.Message.Items))
	for i, w := range resp.Message.Items {
		papers = append(papers, wireToPaper(w, i+1))
	}
	return papers, nil
}

func (c *Client) get(ctx context.Context, u string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, u)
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

func (c *Client) do(ctx context.Context, u string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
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
