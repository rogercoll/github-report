package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	gh "github.com/google/go-github/v69/github"
)

func issueCreatedAt(i *gh.Issue) time.Time { return i.GetCreatedAt().Time }
func issueClosedAt(i *gh.Issue) time.Time  { return i.GetClosedAt().Time }

// SearchPullRequests finds PRs authored by the user that were created,
// merged, or closed within the time range.
func (c *Client) SearchPullRequests(ctx context.Context, tr TimeRange) ([]Contribution, error) {
	fmtRange := tr.Since.Format("2006-01-02T15:04:05") + ".." + tr.Until.Format("2006-01-02T15:04:05")

	queries := []struct {
		q    string
		date func(*gh.Issue) time.Time
	}{
		{fmt.Sprintf("author:%s type:pr created:%s", c.user, fmtRange), issueCreatedAt},
		{fmt.Sprintf("author:%s type:pr merged:%s", c.user, fmtRange), issueClosedAt},
		{fmt.Sprintf("author:%s type:pr closed:%s is:unmerged", c.user, fmtRange), issueClosedAt},
	}

	var all []Contribution
	for _, q := range queries {
		items, err := c.searchIssues(ctx, q.q, KindPullRequest, q.date)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
	}
	return all, nil
}

// SearchIssues finds issues that the user opened, or that were closed during
// the time range where the user is the author or the assignee.
func (c *Client) SearchIssues(ctx context.Context, tr TimeRange) ([]Contribution, error) {
	fmtRange := tr.Since.Format("2006-01-02T15:04:05") + ".." + tr.Until.Format("2006-01-02T15:04:05")

	queries := []struct {
		q    string
		date func(*gh.Issue) time.Time
	}{
		{fmt.Sprintf("author:%s type:issue created:%s", c.user, fmtRange), issueCreatedAt},
		{fmt.Sprintf("author:%s type:issue closed:%s", c.user, fmtRange), issueClosedAt},
		{fmt.Sprintf("assignee:%s type:issue closed:%s", c.user, fmtRange), issueClosedAt},
	}

	var all []Contribution
	for _, q := range queries {
		items, err := c.searchIssues(ctx, q.q, KindIssue, q.date)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
	}
	return all, nil
}

func (c *Client) searchIssues(ctx context.Context, query string, kind Kind, dateOf func(*gh.Issue) time.Time) ([]Contribution, error) {
	opts := &gh.SearchOptions{
		Sort:        "created",
		Order:       "desc",
		ListOptions: gh.ListOptions{PerPage: 100},
	}

	var contributions []Contribution
	for {
		result, resp, err := c.api.Search.Issues(ctx, query, opts)
		if err != nil {
			return nil, err
		}
		for _, issue := range result.Issues {
			contributions = append(contributions, Contribution{
				Kind:   kind,
				Repo:   repoFromURL(issue.GetHTMLURL()),
				Number: issue.GetNumber(),
				Title:  issue.GetTitle(),
				URL:    issue.GetHTMLURL(),
				State:  issue.GetState(),
				Date:   dateOf(issue),
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return contributions, nil
}

// repoFromURL extracts "owner/repo" from a GitHub HTML URL.
func repoFromURL(htmlURL string) string {
	trimmed := strings.TrimPrefix(htmlURL, "https://github.com/")
	parts := strings.Split(trimmed, "/")
	if len(parts) >= 2 {
		return parts[0] + "/" + parts[1]
	}
	return trimmed
}
