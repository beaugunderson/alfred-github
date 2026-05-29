package search

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/sahilm/fuzzy"

	"github.com/beaugunderson/alfred-github/internal/alfred"
	"github.com/beaugunderson/alfred-github/internal/cache"
	"github.com/beaugunderson/alfred-github/internal/frecency"
)

const MaxResults = 20

type subpage struct {
	suffix string
	label  string
	icon   string
}

// First match wins, so order matters: longer/more-specific aliases come first.
var subpages = map[string]subpage{
	"pulls":    {"/pulls", "Pull Requests", "📥"},
	"pr":       {"/pulls", "Pull Requests", "📥"},
	"prs":      {"/pulls", "Pull Requests", "📥"},
	"issues":   {"/issues", "Issues", "🐛"},
	"i":        {"/issues", "Issues", "🐛"},
	"actions":  {"/actions", "Actions", "⚙️"},
	"a":        {"/actions", "Actions", "⚙️"},
	"releases": {"/releases", "Releases", "🚀"},
	"rel":      {"/releases", "Releases", "🚀"},
	"r":        {"/releases", "Releases", "🚀"},
}

func parseQuery(q string) (repoToken, subToken string) {
	q = strings.TrimSpace(q)
	parts := strings.Fields(q)
	switch len(parts) {
	case 0:
		return "", ""
	case 1:
		return parts[0], ""
	default:
		return parts[0], parts[len(parts)-1]
	}
}

type repoSource []cache.Repo

func (r repoSource) String(i int) string { return r[i].FullName }
func (r repoSource) Len() int            { return len(r) }

func Run(query string) {
	c, err := cache.Load()
	if err != nil {
		alfred.EmitMessage("Cache error", err.Error())
		return
	}
	if c == nil || len(c.Repos) == 0 {
		alfred.EmitMessage("No cached repos yet", "Refreshing… try again in a moment")
		return
	}

	repoTok, subTok := parseQuery(query)
	sp, hasSub := subpages[strings.ToLower(subTok)]

	freq, _ := frecency.Load()
	ranked := rank(c.Repos, repoTok, freq)

	if len(ranked) == 0 {
		alfred.EmitMessage(
			fmt.Sprintf("No repos match %q", repoTok),
			"Cache may be stale — try `gh-refresh` in Alfred",
		)
		return
	}

	limit := len(ranked)
	if repoTok != "" && limit > MaxResults {
		limit = MaxResults
	}

	items := make([]alfred.Item, 0, limit)
	for _, r := range ranked[:limit] {
		items = append(items, buildItem(r, hasSub, sp))
	}
	alfred.Emit(items)
}

type ranked struct {
	repo  cache.Repo
	score int
}

func rank(repos []cache.Repo, query string, freq frecency.Store) []cache.Repo {
	if query == "" {
		// Sort by frecency boost first (most-recently-used picks at top), then by push recency.
		type withScore struct {
			r cache.Repo
			s int
		}
		out := make([]withScore, len(repos))
		for i, r := range repos {
			out[i] = withScore{r: r, s: freq.Boost(r.FullName)}
		}
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].s != out[j].s {
				return out[i].s > out[j].s
			}
			return out[i].r.PushedAt > out[j].r.PushedAt
		})
		res := make([]cache.Repo, len(out))
		for i, w := range out {
			res[i] = w.r
		}
		return res
	}

	matches := fuzzy.FindFrom(query, repoSource(repos))
	q := strings.ToLower(query)
	scored := make([]ranked, len(matches))
	for i, m := range matches {
		r := repos[m.Index]
		s := m.Score + adjust(r) + freq.Boost(r.FullName)
		if tokenPrefixMatch(q, tokenize(strings.ToLower(r.FullName))) {
			s += 20
		}
		scored[i] = ranked{repo: r, score: s}
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		return scored[i].repo.PushedAt > scored[j].repo.PushedAt
	})

	out := make([]cache.Repo, len(scored))
	for i, s := range scored {
		out[i] = s.repo
	}
	return out
}

func tokenize(name string) []string {
	return strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == '/'
	})
}

// tokenPrefixMatch reports whether query can be partitioned into non-empty
// chunks where each chunk is a prefix of some token, taken in order. Tokens
// may be skipped. e.g. "caca" matches ["canvas","medical","canvas"] via
// "ca"+skip+"ca". "cmc" matches via "c"+"m"+"c".
func tokenPrefixMatch(query string, tokens []string) bool {
	if query == "" {
		return true
	}
	if len(tokens) == 0 {
		return false
	}
	tok := tokens[0]
	if tokenPrefixMatch(query, tokens[1:]) {
		return true
	}
	for n := 1; n <= len(tok) && n <= len(query); n++ {
		if query[n-1] != tok[n-1] {
			break
		}
		if tokenPrefixMatch(query[n:], tokens[1:]) {
			return true
		}
	}
	return false
}

func adjust(r cache.Repo) int {
	score := 0
	if t, err := time.Parse(time.RFC3339, r.PushedAt); err == nil {
		days := time.Since(t).Hours() / 24
		switch {
		case days < 7:
			score += 15
		case days < 30:
			score += 10
		case days < 180:
			score += 5
		case days < 365:
			score += 0
		case days < 730:
			score -= 5
		default:
			score -= 10
		}
	}
	if r.Archived {
		score -= 10
	}
	if r.Fork {
		score -= 3
	}
	return score
}

func buildItem(r cache.Repo, hasSub bool, sp subpage) alfred.Item {
	title := r.FullName
	arg := r.URL
	subtitle := r.Description

	if hasSub {
		title = fmt.Sprintf("%s  %s %s", r.FullName, sp.icon, sp.label)
		arg = r.URL + sp.suffix
	}

	mods := map[string]alfred.Mod{
		"cmd":   {Valid: true, Arg: r.URL + "/pulls", Subtitle: "📥 Pull Requests"},
		"alt":   {Valid: true, Arg: r.URL + "/issues", Subtitle: "🐛 Issues"},
		"ctrl":  {Valid: true, Arg: r.URL + "/actions", Subtitle: "⚙️  Actions"},
		"shift": {Valid: true, Arg: r.URL + "/releases", Subtitle: "🚀 Releases"},
	}

	if subtitle == "" {
		flags := []string{}
		if r.Private {
			flags = append(flags, "private")
		}
		if r.Archived {
			flags = append(flags, "archived")
		}
		if r.Fork {
			flags = append(flags, "fork")
		}
		subtitle = strings.Join(flags, " · ")
	}

	return alfred.Item{
		UID:      r.FullName,
		Title:    title,
		Subtitle: subtitle,
		Arg:      arg,
		Valid:    true,
		Match:    r.FullName + " " + strings.ReplaceAll(r.FullName, "-", " "),
		Mods:     mods,
		Variables: map[string]string{
			"gh_repo": r.FullName,
		},
	}
}
