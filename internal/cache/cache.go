package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type Repo struct {
	FullName    string `json:"full_name"`
	URL         string `json:"html_url"`
	Description string `json:"description"`
	Private     bool   `json:"private"`
	Archived    bool   `json:"archived"`
	Fork        bool   `json:"fork"`
	PushedAt    string `json:"pushed_at"`
}

type Cache struct {
	RefreshedAt time.Time `json:"refreshed_at"`
	Repos       []Repo    `json:"repos"`
}

const StaleAfter = time.Hour

func Path() string {
	if p := os.Getenv("alfred_workflow_cache"); p != "" {
		return filepath.Join(p, "repos.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Caches", "com.beaugunderson.alfred-github", "repos.json")
}

func Load() (*Cache, error) {
	data, err := os.ReadFile(Path())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var c Cache
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse cache: %w", err)
	}
	return &c, nil
}

func Save(c *Cache) error {
	p := Path()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (c *Cache) Stale() bool {
	return c == nil || time.Since(c.RefreshedAt) > StaleAfter
}
