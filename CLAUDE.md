# alfred-github — context for future Claude sessions

Alfred 5 workflow (macOS, Go) for fast fuzzy navigation to GitHub repos and sub-pages.

## Layout

- `main.go` — entry; dispatches `refresh` / `record` subcommands vs. search. Spawns a detached refresh after every search if the cache is stale.
- `internal/cache/` — JSON cache at `~/Library/Caches/com.beaugunderson.alfred-github/repos.json`. Stale after 1h.
- `internal/frecency/` — JSON store at `~/Library/Application Support/com.beaugunderson.alfred-github/frecency.json`. Atomic write via tmp+rename.
- `internal/refresh/` — shells out to `gh api --paginate /user/repos`. ~20s cold, runs in background.
- `internal/search/` — parses `query [sub]`, scores via sahilm/fuzzy plus custom adjustments, emits Alfred Script Filter JSON.
- `internal/alfred/` — Alfred Script Filter response types (Item has `Variables` for inter-object passing).
- `workflow/info.plist` — `gh` keyword → script filter → run-script (records selection) → open URL; `gh-refresh` keyword → refresh script.
- `scripts/install.sh` — installs into Alfred's workflows dir. Reads `defaults read com.runningwithcrayons.Alfred-Preferences syncfolder` so it lands in the right place when prefs are Dropbox/iCloud-synced.

## Scoring (search/search.go)

Final score = sahilm fuzzy + recency + token-prefix + frecency − penalties.

- Recency (push): <7d +15, <30d +10, <180d +5, <1y 0, <2y −5, else −10.
- Token-prefix bonus (+20): query splits into prefixes of consecutive `-/_.`-separated tokens of `owner/name`. e.g. `caca` matches `canvas-medical/canvas` (tokens `[canvas, medical, canvas]` → `ca` + skip + `ca`) but not `canvas-medical/qa`.
- Frecency: `log2(count+1) * 10 * recency_decay`. 1 select ≈ +10 fresh, decays to ~10% past 90 days.
- Archived: −10. Fork: −3.

Empty-query view sorts by frecency boost first, then push recency, with no result cap (Alfred lazy-renders the full list).

## Selection recording

Each Script Filter item carries a `gh_repo` Alfred variable. On selection, Alfred passes it to a chained Run Script which fires `./gh-alfred record "$gh_repo" &` in the background and prints `$1` (the URL) for the downstream Open URL action.

## Adding a sub-page

Edit the `subpages` map in `internal/search/search.go`. Map alias → `{URLSuffix, Label, Icon}`. The 4 modifier keys are hard-coded in `buildItem`.

## Auth

Uses `gh auth token` indirectly via `gh api`. No PAT management needed. If `gh` is not authenticated, refresh fails and the cache stays empty.

## Why no awgo

The workflow is small enough that vanilla Go is simpler and the binary stays at ~2.2MB. If you ever want workflow update checks, magic args, or background daemon helpers, consider `deanishe/awgo`.

## Workflow gotcha

Alfred silently rejects workflows whose object `uid` values aren't UUIDs. If a new workflow doesn't appear in Alfred Preferences after install, that's the first thing to check.
