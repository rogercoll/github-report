package github

import (
	"context"
	"fmt"
	"strings"

	gh "github.com/google/go-github/v69/github"
)

// SearchReviews finds PRs the user reviewed and retrieves the individual
// review details (state, body, submitted date) within the time range.
// This complements the Events API which is limited to 300 events / 90 days.
func (c *Client) SearchReviews(ctx context.Context, tr TimeRange) ([]Contribution, error) {
	query := fmt.Sprintf("reviewed-by:%s type:pr updated:>%s",
		c.user,
		tr.Since.Format("2006-01-02"),
	)

	opts := &gh.SearchOptions{
		Sort:        "updated",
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
			repo := repoFromURL(issue.GetHTMLURL())
			parts := strings.SplitN(repo, "/", 2)
			if len(parts) != 2 {
				continue
			}
			reviews, err := c.listUserReviews(ctx, parts[0], parts[1], issue.GetNumber(), issue.GetTitle(), tr)
			if err != nil {
				return nil, fmt.Errorf("listing reviews for %s#%d: %w", repo, issue.GetNumber(), err)
			}
			contributions = append(contributions, reviews...)
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return contributions, nil
}

func (c *Client) listUserReviews(ctx context.Context, owner, repo string, number int, title string, tr TimeRange) ([]Contribution, error) {
	opts := &gh.ListOptions{PerPage: 100}
	var contributions []Contribution

	for {
		reviews, resp, err := c.api.PullRequests.ListReviews(ctx, owner, repo, number, opts)
		if err != nil {
			return nil, err
		}
		for _, review := range reviews {
			if review.GetUser().GetLogin() != c.user {
				continue
			}
			submitted := review.GetSubmittedAt().Time
			if submitted.Before(tr.Since) || submitted.After(tr.Until) {
				continue
			}
			prURL := fmt.Sprintf("https://github.com/%s/%s/pull/%d", owner, repo, number)
			contributions = append(contributions, Contribution{
				Kind:   KindReview,
				Repo:   owner + "/" + repo,
				Number: number,
				Title:  fallbackTitle(title, owner+"/"+repo, number),
				URL:    fallbackURL(review.GetHTMLURL(), prURL),
				State:  review.GetState(),
				Body:   truncate(review.GetBody(), 120),
				Date:   submitted,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return contributions, nil
}
