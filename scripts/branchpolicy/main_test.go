package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIssueNumber(t *testing.T) {
	for _, tc := range []struct {
		branch string
		want   string
	}{
		{"feature/issue-64", "64"},
		{"fix/issue-66", "66"},
		{"feature/issue-1", "1"},
		{"fix/issue-12345678901234567890", "12345678901234567890"},
		{"feature/issue-0", ""},
		{"fix/issue-01", ""},
		{"feature/issue-64-tracking-diagnostics", ""},
		{"feat/issue-64", ""},
		{"docs/issue-76", ""},
		{"Feature/issue-64", ""},
		{"fix/issue--1", ""},
		{"feature/issue-1/extra", ""},
		{"feature/issue-1\n", ""},
		{"main", ""},
		{"gh-pages", ""},
		{"archive/old", ""},
	} {
		t.Run(tc.branch, func(t *testing.T) {
			got, err := issueNumber(tc.branch)
			if got != tc.want || (err == nil) != (tc.want != "") {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	const owner = "example/homepage"
	for _, tc := range []struct {
		name, head, base, headRepo, baseRepo, body string
		ok                                        bool
	}{
		{"feature", "feature/issue-64", "main", owner, owner, "Description\nRefs #64\n", true},
		{"fix", "fix/issue-66", "main", owner, owner, "Closes #66", true},
		{"wrong issue", "fix/issue-66", "main", owner, owner, "Refs #6", false},
		{"prefix match", "fix/issue-66", "main", owner, owner, "Refs #660", false},
		{"foreign issue", "fix/issue-66", "main", owner, owner, "Refs other/repo#66", false},
		{"fork", "fix/issue-66", "main", "other/homepage", owner, "Refs #66", false},
		{"wrong base", "fix/issue-66", "gh-pages", owner, owner, "Refs #66", false},
		{"foreign base", "fix/issue-66", "main", owner, "other/homepage", "Refs #66", false},
		{"legacy", "feature/issue-64-old", "main", owner, owner, "Refs #64", false},
		{"automation", "dependabot/update", "main", owner, owner, "Refs #66", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var e event
			e.Repository.FullName = owner
			e.PullRequest.Head = ref{tc.head, repo{tc.headRepo}}
			e.PullRequest.Base = ref{tc.base, repo{tc.baseRepo}}
			e.PullRequest.Body = tc.body
			called := false
			err := validate(e, owner, func(n string) error {
				called = true
				if n != "64" && n != "66" {
					t.Fatalf("unexpected Issue %q", n)
				}
				return nil
			})
			if (err == nil) != tc.ok || called != tc.ok {
				t.Fatalf("error=%v lookup=%v; want success=%v", err, called, tc.ok)
			}
		})
	}
}

func TestLookupIssue(t *testing.T) {
	for _, tc := range []struct {
		name, response string
		status         int
		ok             bool
	}{
		{"issue", `{"number":66,"state":"open"}`, 200, true},
		{"PR", `{"number":66,"pull_request":{}}`, 200, false},
		{"wrong number", `{"number":6}`, 200, false},
		{"missing", "", 404, false},
		{"denied", "", 403, false},
		{"unavailable", "", 503, false},
		{"malformed", "{", 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/repos/example/homepage/issues/66" || r.Header.Get("Authorization") != "Bearer synthetic-test-token" {
					t.Error("incorrect read-only Issue lookup")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.response)
			}))
			defer s.Close()
			err := lookupIssue(s.Client(), s.URL, "example/homepage", "synthetic-test-token", "66")
			if (err == nil) != tc.ok {
				t.Fatalf("error=%v; want success=%v", err, tc.ok)
			}
		})
	}
}
