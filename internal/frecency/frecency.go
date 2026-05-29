package frecency

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"
)

type Entry struct {
	Count    int       `json:"count"`
	LastUsed time.Time `json:"last_used"`
}

type Store map[string]Entry

func Path() string {
	if p := os.Getenv("alfred_workflow_data"); p != "" {
		return filepath.Join(p, "frecency.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "com.beaugunderson.alfred-github", "frecency.json")
}

func Load() (Store, error) {
	data, err := os.ReadFile(Path())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Store{}, nil
		}
		return nil, err
	}
	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return Store{}, nil
	}
	return s, nil
}

func save(s Store) error {
	p := Path()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func Record(repo string) error {
	if repo == "" {
		return nil
	}
	s, err := Load()
	if err != nil {
		return err
	}
	e := s[repo]
	e.Count++
	e.LastUsed = time.Now()
	s[repo] = e
	return save(s)
}

// Boost returns a score adjustment for the given repo based on selection
// frequency and recency. Modeled loosely on zoxide:
//   - log2(count + 1) * 10 → 1 select = +10, 3 = +20, 7 = +30, 15 = +40
//   - multiplied by a recency decay so old picks fade.
func (s Store) Boost(repo string) int {
	e, ok := s[repo]
	if !ok || e.Count == 0 {
		return 0
	}
	base := math.Log2(float64(e.Count+1)) * 10

	days := time.Since(e.LastUsed).Hours() / 24
	var mult float64
	switch {
	case days < 1:
		mult = 1.0
	case days < 7:
		mult = 0.8
	case days < 30:
		mult = 0.5
	case days < 90:
		mult = 0.3
	default:
		mult = 0.1
	}
	return int(base * mult)
}
