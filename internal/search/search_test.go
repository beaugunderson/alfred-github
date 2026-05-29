package search

import (
	"testing"
	"time"

	"github.com/beaugunderson/alfred-github/internal/cache"
)

func TestTokenPrefixMatch(t *testing.T) {
	cases := []struct {
		query  string
		tokens []string
		want   bool
	}{
		{"caca", []string{"canvas", "medical", "canvas"}, true},
		{"caca", []string{"canvas", "medical", "qa"}, false},
		{"caca", []string{"canvas", "medical", "arena"}, false},
		{"cmc", []string{"canvas", "medical", "canvas"}, true},
		{"cmc", []string{"canvas", "medical", "ccda"}, true},
		{"cmh", []string{"canvas", "medical", "canvas", "hyperscribe"}, true},
		{"cmh", []string{"canvas", "medical", "handbook"}, true},
		{"xyz", []string{"canvas", "medical", "canvas"}, false},
		{"", []string{"canvas"}, true},
		{"c", []string{}, false},
	}
	for _, tc := range cases {
		got := tokenPrefixMatch(tc.query, tc.tokens)
		if got != tc.want {
			t.Errorf("tokenPrefixMatch(%q, %v) = %v, want %v", tc.query, tc.tokens, got, tc.want)
		}
	}
}

func TestRankRecency(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	old := time.Now().AddDate(-4, 0, 0).UTC().Format(time.RFC3339)

	repos := []cache.Repo{
		{FullName: "canvas-medical/ccda", URL: "https://github.com/canvas-medical/ccda", PushedAt: old},
		{FullName: "canvas-medical/canvas", URL: "https://github.com/canvas-medical/canvas", PushedAt: now},
		{FullName: "canvas-medical/console", URL: "https://github.com/canvas-medical/console", PushedAt: now},
	}
	got := rank(repos, "cmc", nil)
	if len(got) == 0 || got[0].FullName != "canvas-medical/canvas" {
		t.Errorf("cmc top = %v, want canvas-medical/canvas", topNames(got))
	}
}

func TestRankTokenPrefix(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	repos := []cache.Repo{
		{FullName: "canvas-medical/qa", URL: "_", PushedAt: now},
		{FullName: "canvas-medical/arena", URL: "_", PushedAt: now},
		{FullName: "canvas-medical/canvas", URL: "_", PushedAt: now},
	}
	got := rank(repos, "caca", nil)
	if len(got) == 0 || got[0].FullName != "canvas-medical/canvas" {
		t.Errorf("caca top = %v, want canvas-medical/canvas", topNames(got))
	}
}

func TestParseQuery(t *testing.T) {
	cases := []struct {
		in       string
		repo     string
		subToken string
	}{
		{"cmc", "cmc", ""},
		{"cmc pr", "cmc", "pr"},
		{"  cmc   issues  ", "cmc", "issues"},
		{"", "", ""},
	}
	for _, tc := range cases {
		r, s := parseQuery(tc.in)
		if r != tc.repo || s != tc.subToken {
			t.Errorf("parseQuery(%q) = (%q, %q), want (%q, %q)", tc.in, r, s, tc.repo, tc.subToken)
		}
	}
}

func topNames(rs []cache.Repo) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.FullName
	}
	return out
}
