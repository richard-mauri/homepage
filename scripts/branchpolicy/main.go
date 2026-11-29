// Command branchpolicy validates a Homepage integration PR using its event and
// the owning repository's issue API. It does not create or modify branches.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var canonical = regexp.MustCompile(`^(feature|fix)/issue-([1-9][0-9]*)$`)

type repo struct {
	FullName string `json:"full_name"`
}

type ref struct {
	Ref  string `json:"ref"`
	Repo repo   `json:"repo"`
}

type event struct {
	Repository  repo `json:"repository"`
	PullRequest struct {
		Head ref    `json:"head"`
		Base ref    `json:"base"`
		Body string `json:"body"`
	} `json:"pull_request"`
}

func issueNumber(branch string) (string, error) {
	m := canonical.FindStringSubmatch(branch)
	if m == nil {
		return "", fmt.Errorf("head must match feature/issue-N or fix/issue-N with positive decimal N")
	}
	return m[2], nil
}

// This repository has no grandfathered active PRs at adoption. No historical
// branch, generic automation prefix or fork bypass is granted by this check.
func validate(e event, owningRepo string, lookup func(string) error) error {
	p := e.PullRequest
	if owningRepo == "" || e.Repository.FullName != owningRepo ||
		p.Base.Repo.FullName != owningRepo || p.Head.Repo.FullName != owningRepo || p.Base.Ref != "main" {
		return fmt.Errorf("PR must originate in the owning repository and target main")
	}
	n, err := issueNumber(p.Head.Ref)
	if err != nil {
		return err
	}
	linked := false
	for _, line := range strings.Split(p.Body, "\n") {
		line = strings.TrimSpace(line)
		if line == "Refs #"+n || line == "Closes #"+n {
			linked = true
		}
	}
	if !linked {
		return fmt.Errorf("PR description needs a standalone Refs #%s or Closes #%s line", n, n)
	}
	return lookup(n)
}

func lookupIssue(client *http.Client, api, owningRepo, token, n string) error {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(api, "/")+"/repos/"+owningRepo+"/issues/"+n, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Issue API request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("owning Issue #%s lookup failed (HTTP %d)", n, resp.StatusCode)
	}
	var issue struct {
		Number      json.Number     `json:"number"`
		PullRequest json.RawMessage `json:"pull_request"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&issue); err != nil {
		return fmt.Errorf("invalid Issue API response: %w", err)
	}
	if issue.Number.String() != n || len(issue.PullRequest) != 0 {
		return fmt.Errorf("#%s is not the owning Issue", n)
	}
	return nil
}

func run() error {
	raw, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil {
		return err
	}
	var e event
	if err := json.Unmarshal(raw, &e); err != nil {
		return err
	}
	owningRepo, token, api := os.Getenv("GITHUB_REPOSITORY"), os.Getenv("GITHUB_TOKEN"), os.Getenv("GITHUB_API_URL")
	if token == "" || api != "https://api.github.com" {
		return fmt.Errorf("missing CI token or unexpected GitHub API URL")
	}
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return validate(e, owningRepo, func(n string) error {
		return lookupIssue(client, api, owningRepo, token, n)
	})
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Canonical PR branch and owning Issue verified")
}
