package github

import (
	"context"
	"fmt"
	"sort"

	gh "github.com/google/go-github/v69/github"
	"golang.org/x/oauth2"
)

// Client wraps the GitHub API and the target username.
type Client struct {
	api  *gh.Client
	user string
}

// NewClient creates an authenticated GitHub client for the given user.
func NewClient(token, user string) *Client {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(context.Background(), ts)
	return &Client{
		api:  gh.NewClient(tc),
		user: user,
	}
}

// FetchAll retrieves all contributions (PRs, issues, reviews, comments)
// within the given time range and returns them sorted by date descending.
func (c *Client) FetchAll(ctx context.Context, tr TimeRange) ([]Contribution, error) {
	var all []Contribution

	prs, err := c.SearchPullRequests(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("searching pull requests: %w", err)
	}
	all = append(all, prs...)

	issues, err := c.SearchIssues(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("searching issues: %w", err)
	}
	all = append(all, issues...)

	reviews, err := c.SearchReviews(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("searching reviews: %w", err)
	}
	all = append(all, reviews...)

	events, err := c.FetchEvents(ctx, tr)
	if err != nil {
		return nil, fmt.Errorf("fetching events: %w", err)
	}
	all = append(all, events...)

	all = dedup(all)

	sort.Slice(all, func(i, j int) bool {
		return all[i].Date.After(all[j].Date)
	})

	return all, nil
}

// dedup removes contributions with the same URL, keeping the first occurrence.
func dedup(contributions []Contribution) []Contribution {
	seen := make(map[string]bool)
	unique := make([]Contribution, 0, len(contributions))
	for _, c := range contributions {
		if c.URL != "" && seen[c.URL] {
			continue
		}
		if c.URL != "" {
			seen[c.URL] = true
		}
		unique = append(unique, c)
	}
	return unique
}
