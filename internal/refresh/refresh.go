package refresh

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/beaugunderson/alfred-github/internal/cache"
)

func Run() error {
	cmd := exec.Command(
		"gh", "api", "--paginate",
		"-H", "Accept: application/vnd.github+json",
		"/user/repos?per_page=100&sort=pushed&affiliation=owner,collaborator,organization_member",
	)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("gh api failed: %s", string(ee.Stderr))
		}
		return fmt.Errorf("gh api failed: %w", err)
	}

	repos, err := parsePages(out)
	if err != nil {
		return err
	}

	return cache.Save(&cache.Cache{
		RefreshedAt: time.Now(),
		Repos:       repos,
	})
}

// gh api --paginate emits each page's JSON array back-to-back. Decode in a loop —
// json.Decoder handles both a single merged array and multiple concatenated arrays.
func parsePages(raw []byte) ([]cache.Repo, error) {
	var all []cache.Repo
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var page []cache.Repo
		if err := dec.Decode(&page); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("decode page: %w", err)
		}
		all = append(all, page...)
	}
	return all, nil
}
