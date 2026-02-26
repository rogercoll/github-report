package github

import "time"

// Kind classifies a GitHub contribution.
type Kind string

const (
	KindPullRequest Kind = "pull_request"
	KindIssue       Kind = "issue"
	KindReview      Kind = "review"
	KindComment     Kind = "comment"
)

// Contribution represents a single GitHub activity item.
type Contribution struct {
	Kind   Kind
	Repo   string
	Number int
	Title  string
	URL    string
	State  string
	Body   string
	Date   time.Time
}

// TimeRange defines a bounded time window for querying contributions.
type TimeRange struct {
	Since time.Time
	Until time.Time
}
