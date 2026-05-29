package alfred

import (
	"encoding/json"
	"os"
)

type Mod struct {
	Valid    bool   `json:"valid"`
	Arg      string `json:"arg"`
	Subtitle string `json:"subtitle"`
}

type Item struct {
	UID       string            `json:"uid,omitempty"`
	Title     string            `json:"title"`
	Subtitle  string            `json:"subtitle,omitempty"`
	Arg       string            `json:"arg,omitempty"`
	Match     string            `json:"match,omitempty"`
	Valid     bool              `json:"valid"`
	Mods      map[string]Mod    `json:"mods,omitempty"`
	Icon      *Icon             `json:"icon,omitempty"`
	Variables map[string]string `json:"variables,omitempty"`
}

type Icon struct {
	Path string `json:"path"`
}

type Response struct {
	Items []Item `json:"items"`
}

func Emit(items []Item) {
	if items == nil {
		items = []Item{}
	}
	out := Response{Items: items}
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(out)
}

func EmitMessage(title, subtitle string) {
	Emit([]Item{{Title: title, Subtitle: subtitle, Valid: false}})
}
