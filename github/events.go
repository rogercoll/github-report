package github

import (
	"context"
	"fmt"
	"strings"

	gh "github.com/google/go-github/v69/github"
)

// FetchEvents retrieves reviews and comments from the user's event stream.
// It only collects events within the given time range.
func (c *Client) FetchEvents(ctx context.Context, tr TimeRange) ([]Contribution, error) {
	opts := &gh.ListOptions{PerPage: 100}
	var contributions []Contribution

	for {
		events, resp, err := c.api.Activity.ListEventsPerformedByUser(ctx, c.user, false, opts)
		if err != nil {
			return nil, err
		}

		pastRange := false
		for _, event := range events {
			created := event.GetCreatedAt().Time
			if created.After(tr.Until) {
				continue
			}
			if created.Before(tr.Since) {
				pastRange = true
				break
			}
			if contribs := parseEvent(event); len(contribs) > 0 {
				contributions = append(contributions, contribs...)
			}
		}

		if pastRange || resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return contributions, nil
}

func parseEvent(event *gh.Event) []Contribution {
	payload, err := event.ParsePayload()
	if err != nil {
		return nil
	}

	repo := event.GetRepo().GetName()
	date := event.GetCreatedAt().Time

	switch p := payload.(type) {
	case *gh.PullRequestReviewEvent:
		if p.GetAction() != "submitted" {
			return nil
		}
		pr := p.GetPullRequest()
		return []Contribution{{
			Kind:   KindReview,
			Repo:   repo,
			Number: pr.GetNumber(),
			Title:  fallbackTitle(pr.GetTitle(), repo, pr.GetNumber()),
			URL:    fallbackURL(p.GetReview().GetHTMLURL(), pr.GetHTMLURL()),
			State:  p.GetReview().GetState(),
			Body:   truncate(p.GetReview().GetBody(), 120),
			Date:   date,
		}}

	case *gh.IssueCommentEvent:
		if p.GetAction() != "created" {
			return nil
		}
		issue := p.GetIssue()
		return []Contribution{{
			Kind:   KindComment,
			Repo:   repo,
			Number: issue.GetNumber(),
			Title:  fallbackTitle(issue.GetTitle(), repo, issue.GetNumber()),
			URL:    fallbackURL(p.GetComment().GetHTMLURL(), issue.GetHTMLURL()),
			Body:   truncate(p.GetComment().GetBody(), 120),
			Date:   date,
		}}

	case *gh.PullRequestReviewCommentEvent:
		if p.GetAction() != "created" {
			return nil
		}
		pr := p.GetPullRequest()
		return []Contribution{{
			Kind:   KindComment,
			Repo:   repo,
			Number: pr.GetNumber(),
			Title:  fallbackTitle(pr.GetTitle(), repo, pr.GetNumber()),
			URL:    fallbackURL(p.GetComment().GetHTMLURL(), pr.GetHTMLURL()),
			Body:   truncate(p.GetComment().GetBody(), 120),
			Date:   date,
		}}

	case *gh.IssuesEvent:
		if p.GetAction() != "closed" {
			return nil
		}
		issue := p.GetIssue()
		return []Contribution{{
			Kind:   KindIssue,
			Repo:   repo,
			Number: issue.GetNumber(),
			Title:  fallbackTitle(issue.GetTitle(), repo, issue.GetNumber()),
			URL:    issue.GetHTMLURL(),
			State:  "closed",
			Date:   date,
		}}
	}

	return nil
}

// fallbackURL returns the first non-empty URL.
func fallbackURL(urls ...string) string {
	for _, u := range urls {
		if u != "" {
			return u
		}
	}
	return ""
}

// fallbackTitle returns title, or "repo#number" when the API omits it.
func fallbackTitle(title, repo string, number int) string {
	if title != "" {
		return title
	}
	return fmt.Sprintf("%s#%d", repo, number)
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
