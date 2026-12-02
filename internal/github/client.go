package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	token   string
	baseUrl string
	http    *http.Client
}

func (c *Client) listAll(ctx context.Context, url string) ([]Repository, error) {
	var all []Repository
	for url != "" {
		var page []Repository
		next, err := c.getJSON(ctx, url, &page)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		url = next
	}
	return all, nil
}

func New(token string) *Client {
	return &Client{
		token:   token,
		baseUrl: "https://api.github.com",
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) ListOwnRepos(ctx context.Context) ([]Repository, error) {
	url := c.baseUrl + "/user/repos?per_page=100&affiliation=owner&sort=updated"
	return c.listAll(ctx, url)
}

func (c *Client) getJSON(ctx context.Context, url string, v any) (next string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("request %s: %w", req.URL.Path, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return "", ErrUnauthorized
	case resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0",
		resp.StatusCode == http.StatusTooManyRequests:
		return "", &RateLimitError{Reset: parseReset(resp.Header.Get("X-RateLimit-Reset"))}
	case resp.StatusCode != http.StatusOK:
		return "", fmt.Errorf("github: %s returned %s", req.URL.Path, resp.Status)
	}

	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return "", fmt.Errorf("decode %s: %w", req.URL.Path, err)
	}
	return nextPageURL(resp.Header.Get("Link")), nil
}

func nextPageURL(link string) string {
	for entry := range strings.SplitSeq(link, ",") {
		parts := strings.Split(entry, ";")
		if len(parts) < 2 {
			continue
		}
		u := strings.TrimSpace(parts[0])
		if !strings.HasPrefix(u, "<") || !strings.HasSuffix(u, ">") {
			continue
		}
		for _, p := range parts[1:] {
			if strings.TrimSpace(p) == `rel="next"` {
				return u[1 : len(u)-1]
			}
		}
	}
	return ""
}
