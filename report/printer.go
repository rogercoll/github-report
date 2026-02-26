package report

import (
	"fmt"
	"strings"

	"github.com/rogercoll/github-report/github"
)

// Section maps a contribution kind to a display title.
type Section struct {
	Title string
	Kind  github.Kind
}

var sections = []Section{
	{"Pull Requests", github.KindPullRequest},
	{"Issues", github.KindIssue},
	{"Reviews", github.KindReview},
	{"Comments", github.KindComment},
}

// Print outputs a formatted report of contributions grouped by kind.
func Print(user string, tr github.TimeRange, contributions []github.Contribution) {
	fmt.Printf("GitHub Report for %s\n", user)
	fmt.Printf("Period: %s to %s\n",
		tr.Since.Format("Jan 02, 2006 15:04"),
		tr.Until.Format("Jan 02, 2006 15:04"),
	)
	fmt.Printf("Total contributions: %d\n", len(contributions))

	grouped := groupByKind(contributions)

	for _, s := range sections {
		items := grouped[s.Kind]
		if len(items) == 0 {
			continue
		}
		printSection(s.Title, items)
	}
}

func groupByKind(contributions []github.Contribution) map[github.Kind][]github.Contribution {
	m := make(map[github.Kind][]github.Contribution)
	for _, c := range contributions {
		m[c.Kind] = append(m[c.Kind], c)
	}
	return m
}

func printSection(title string, items []github.Contribution) {
	fmt.Printf("\n%s (%d)\n", title, len(items))
	fmt.Println(strings.Repeat("-", 60))

	for _, item := range items {
		label := item.Repo
		if item.Number > 0 {
			label = fmt.Sprintf("%s#%d", item.Repo, item.Number)
		}

		if item.State != "" {
			fmt.Printf("  [%s] %s\n", strings.ToUpper(item.State), label)
		} else {
			fmt.Printf("  %s\n", label)
		}

		fmt.Printf("  %s\n", item.Title)
		fmt.Printf("  %s  %s\n", item.Date.Local().Format("Jan 02 15:04"), item.URL)

		if item.Body != "" {
			fmt.Printf("  > %s\n", item.Body)
		}
		fmt.Println()
	}
}
