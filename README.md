# alfred-github

Alfred workflow for fast fuzzy navigation to GitHub repos and their sub-pages. macOS only, written in Go.

## What it does

Type `gh` in Alfred, then a fuzzy query — hit return to open the repo. Type `gh` alone (or with a single space) to see every accessible repo in frecency order.

```
gh cmc            → canvas-medical/canvas
gh cmc pr         → canvas-medical/canvas/pulls
gh caca i         → canvas-medical/canvas/issues
gh chyp a         → canvas-medical/canvas-hyperscribe/actions
```

Ranking blends sahilm/fuzzy scoring with:

- **Initialisms / token-prefix matching** — `caca` splits cleanly across `canvas-medical/canvas` (`ca` + `ca`) but not `canvas-medical/qa`, so the right repo wins.
- **Push recency** — recently active repos get up to +15; multi-year-stale repos get up to -10.
- **Frecency** — each selection bumps a counter, decayed over time (zoxide-style), so the repos you actually open gravitate to the top.
- **Archived / fork penalties** — keep noisy results out of the way.

### Sub-page suffixes

Append a second word to land directly on a sub-page:

| suffix                 | page          |
| ---------------------- | ------------- |
| `pr`, `prs`, `pulls`   | Pull Requests |
| `i`, `issues`          | Issues        |
| `a`, `actions`         | Actions       |
| `r`, `rel`, `releases` | Releases      |

### Modifier keys

Pick any result without typing a suffix and hold a modifier:

| key | opens         |
| --- | ------------- |
| ⌘   | Pull Requests |
| ⌥   | Issues        |
| ⌃   | Actions       |
| ⇧   | Releases      |

### Refresh

The cache lives at `~/Library/Caches/com.beaugunderson.alfred-github/repos.json` and auto-refreshes in the background when it gets older than an hour. To force a refresh, run `gh-refresh` in Alfred.

Frecency data lives at `~/Library/Application Support/com.beaugunderson.alfred-github/frecency.json`.

## Requirements

- macOS (Apple Silicon or Intel — the build defaults to your host arch)
- [`gh` CLI](https://cli.github.com/) logged in (`gh auth status` should show "Logged in")
- Alfred 5 with the Powerpack

## Install

```sh
make install
```

This builds the binary and drops it into Alfred's workflows directory (or updates an existing install). It honors Alfred's `syncfolder` preference, so if your prefs are synced via Dropbox/iCloud the install lands in the right place.

First launch is slow (~20s) while `gh api --paginate /user/repos` fetches every repo you can access. After that, results render in single-digit milliseconds.

To share with others, build a `.alfredworkflow` bundle:

```sh
make bundle
# → build/GitHub-Repo-Jump.alfredworkflow
```

Double-click to install via Alfred's UI (which sidesteps the sync-folder gotcha).

## Architecture

- `gh api --paginate /user/repos` fetches every accessible repo (owned + collaborator + org member). Uses the same auth as your `gh` CLI; no PAT management.
- Results cached as JSON; search reads cache only, so cold-path latency is ~5ms across 800+ repos.
- Each selection chains through a small Run Script that records the pick (`./gh-alfred record "$gh_repo"`) before handing the URL off to the Open URL action.
- Background refresh is fire-and-forget via `setsid` on a detached child process.

## Development

```sh
make build   # compile binary
make test    # unit tests
./gh-alfred cmc | jq          # smoke test from CLI
./gh-alfred refresh           # force a refresh
./gh-alfred record some/repo  # record a selection
```

## License

MIT
