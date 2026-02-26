package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/rogercoll/github-report/github"
	"github.com/rogercoll/github-report/report"
	"github.com/rogercoll/github-report/timeutil"
)

func main() {
	user := flag.String("user", "", "GitHub username (required)")
	since := flag.String("since", "1w", "start of time range (e.g. 2d, 1w, 3m, 2026-01-01)")
	until := flag.String("until", "", "end of time range (default: now)")
	httpAddr := flag.String("http", "", "serve interactive HTML report at this address (e.g. :3333)")
	flag.Parse()

	if *user == "" {
		fmt.Fprintln(os.Stderr, "error: -user is required")
		flag.Usage()
		os.Exit(1)
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "error: GITHUB_TOKEN environment variable is required")
		os.Exit(1)
	}

	start, err := timeutil.Parse(*since)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid -since value: %v\n", err)
		os.Exit(1)
	}

	end := time.Now()
	if *until != "" {
		end, err = timeutil.Parse(*until)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: invalid -until value: %v\n", err)
			os.Exit(1)
		}
	}

	if start.After(end) {
		fmt.Fprintln(os.Stderr, "error: -since must be before -until")
		os.Exit(1)
	}

	tr := github.TimeRange{Since: start, Until: end}
	client := github.NewClient(token, *user)

	contributions, err := client.FetchAll(context.Background(), tr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if *httpAddr != "" {
		if err := report.ServeHTML(*user, tr, contributions, *httpAddr); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	report.Print(*user, tr, contributions)
}
