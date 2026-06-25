package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/oscarala/git-leak-check/internal/classify"
	"golang.org/x/sync/errgroup"
)

const (
	baseURL   = "https://api.github.com"
	userAgent = "git-leak-check/1.0 (https://github.com/oscarala/git-leak-check)"
)

// Client is a minimal GitHub REST API client.
type Client struct {
	http    *http.Client
	token   string
	mu      sync.Mutex
	limited bool // true while we are pausing for rate-limit
}

// NewClient returns a Client optionally authenticated with a PAT.
func NewClient(token string) *Client {
	return &Client{
		http: &http.Client{
			Timeout: 15 * time.Second,
		},
		token: token,
	}
}

// GetUser fetches basic user info; returns error on 404.
func (c *Client) GetUser(ctx context.Context, username string) (User, error) {
	var u User
	if err := c.get(ctx, fmt.Sprintf("/users/%s", username), &u); err != nil {
		return u, err
	}
	return u, nil
}

// ListRepos returns all public repos for the given user (pagination handled).
func (c *Client) ListRepos(ctx context.Context, username string) ([]Repo, error) {
	var all []Repo
	url := fmt.Sprintf("%s/users/%s/repos?type=public&per_page=100", baseURL, username)
	for url != "" {
		var page []Repo
		next, err := c.getURL(ctx, url, &page)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		url = next
	}
	return all, nil
}

// ListCommits fetches up to perPage commits by username in the given repo.
func (c *Client) ListCommits(ctx context.Context, owner, repo, username string, perPage int) ([]CommitResponse, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/commits?author=%s&per_page=%d",
		baseURL, owner, repo, username, perPage)
	var commits []CommitResponse
	_, err := c.getURL(ctx, url, &commits)
	return commits, err
}

// ScanOptions configures the scanning behaviour.
type ScanOptions struct {
	Username       string
	CommitsPerRepo int
	IncludeForks   bool
	Workers        int
	OnProgress     func(repo string, done, total int)
}

// ScanResult is the aggregated output of a scan.
type ScanResult struct {
	Username string
	Records  map[string]*EmailRecord // keyed by e-mail address
	IPs      map[string]*IPRecord    // keyed by IP address
}

// Scan runs the full scan and returns aggregated EmailRecords.
func (c *Client) Scan(ctx context.Context, opts ScanOptions) (*ScanResult, error) {
	if opts.Workers <= 0 {
		opts.Workers = 5
	}

	repos, err := c.ListRepos(ctx, opts.Username)
	if err != nil {
		return nil, fmt.Errorf("listing repos: %w", err)
	}

	if !opts.IncludeForks {
		filtered := repos[:0]
		for _, r := range repos {
			if !r.Fork {
				filtered = append(filtered, r)
			}
		}
		repos = filtered
	}

	result := &ScanResult{
		Username: opts.Username,
		Records:  make(map[string]*EmailRecord),
		IPs:      make(map[string]*IPRecord),
	}

	var (
		mu    sync.Mutex
		total = len(repos)
		done  int
	)

	sem := make(chan struct{}, opts.Workers)
	g, gctx := errgroup.WithContext(ctx)

	for _, r := range repos {
		repo := r
		g.Go(func() error {
			sem <- struct{}{}
			defer func() { <-sem }()

			commits, err := c.ListCommits(gctx, repo.Owner.Login, repo.Name, opts.Username, opts.CommitsPerRepo)
			if err != nil {
				// Non-fatal: empty repo, archived, or network blip — skip silently.
				mu.Lock()
				done++
				if opts.OnProgress != nil {
					opts.OnProgress(repo.Name, done, total)
				}
				mu.Unlock()
				return nil
			}

			mu.Lock()
			defer mu.Unlock()

			done++
			if opts.OnProgress != nil {
				opts.OnProgress(repo.Name, done, total)
			}

			for _, commit := range commits {
				recordEmail(result.Records, commit.Commit.Author, repo.FullName, commit.SHA)
				// Also capture committer if different from author.
				if commit.Commit.Committer.Email != commit.Commit.Author.Email {
					recordEmail(result.Records, commit.Commit.Committer, repo.FullName, commit.SHA)
				}
				// Scan the commit message for exposed IP addresses.
				recordIPs(result.IPs, commit.Commit.Message, repo.FullName, commit.SHA, commit.Commit.Author.Date)
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return result, nil
}

// recordEmail upserts a commit actor into the records map.
func recordEmail(records map[string]*EmailRecord, actor CommitActor, repo, sha string) {
	if actor.Email == "" {
		return
	}

	rec, exists := records[actor.Email]
	if !exists {
		rec = &EmailRecord{Email: actor.Email}
		records[actor.Email] = rec
	}

	rec.CommitCount++

	// Accumulate unique names.
	nameKnown := false
	for _, n := range rec.Names {
		if n == actor.Name {
			nameKnown = true
			break
		}
	}
	if !nameKnown && actor.Name != "" {
		rec.Names = append(rec.Names, actor.Name)
	}

	occ := Occurrence{Repo: repo, SHA: sha, Date: actor.Date}

	if rec.FirstSeen.Date.IsZero() || actor.Date.Before(rec.FirstSeen.Date) {
		rec.FirstSeen = occ
	}
	if actor.Date.After(rec.LastSeen.Date) {
		rec.LastSeen = occ
	}
}

// recordIPs extracts IP addresses from text and upserts them into the map.
func recordIPs(records map[string]*IPRecord, text, repo, sha string, date time.Time) {
	for _, ip := range classify.ExtractIPs(text) {
		rec, exists := records[ip]
		if !exists {
			rec = &IPRecord{IP: ip}
			records[ip] = rec
		}

		rec.CommitCount++

		occ := Occurrence{Repo: repo, SHA: sha, Date: date}
		if rec.FirstSeen.Date.IsZero() || date.Before(rec.FirstSeen.Date) {
			rec.FirstSeen = occ
		}
		if date.After(rec.LastSeen.Date) {
			rec.LastSeen = occ
		}
	}
}

// --- HTTP helpers ---

var linkNextRe = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

// get performs a GET request to a path relative to baseURL.
func (c *Client) get(ctx context.Context, path string, v any) error {
	_, err := c.getURL(ctx, baseURL+path, v)
	return err
}

// getURL performs a GET request to a full URL and returns the next-page URL.
func (c *Client) getURL(ctx context.Context, url string, v any) (next string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	c.handleRateLimit(resp)

	switch resp.StatusCode {
	case http.StatusOK:
		// ok
	case http.StatusNotFound:
		return "", fmt.Errorf("not found: %s", url)
	case http.StatusForbidden, http.StatusTooManyRequests:
		return "", fmt.Errorf("rate limit exceeded (HTTP %d) — use --token to raise it from 60 to 5 000 req/h", resp.StatusCode)
	case http.StatusUnauthorized:
		return "", fmt.Errorf("unauthorized — check your --token")
	default:
		return "", fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}

	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	// Parse Link header for pagination.
	if link := resp.Header.Get("Link"); link != "" {
		if m := linkNextRe.FindStringSubmatch(link); len(m) == 2 {
			next = m[1]
		}
	}

	return next, nil
}

// handleRateLimit sleeps if we are very close to exhausting the rate limit.
func (c *Client) handleRateLimit(resp *http.Response) {
	remaining := resp.Header.Get("X-RateLimit-Remaining")
	reset := resp.Header.Get("X-RateLimit-Reset")
	if remaining == "" || reset == "" {
		return
	}
	rem, err1 := strconv.Atoi(remaining)
	resetTS, err2 := strconv.ParseInt(reset, 10, 64)
	if err1 != nil || err2 != nil {
		return
	}
	if rem > 5 {
		return
	}
	// We have ≤ 5 requests left — pause until the window resets.
	until := time.Unix(resetTS, 0)
	wait := time.Until(until) + 2*time.Second
	if wait > 0 {
		time.Sleep(wait)
	}
}
