// Package themes holds Clipiary's themes: v1's theme files (JSON, v1's format,
// docs/v2/Spec.md §14), built in or the user's own in the data directory's
// themes folder. The frontend turns a theme into its look; Go only reads what
// the native window needs (Look).
package themes

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed builtin/*.json
var builtin embed.FS

// Default is the theme a new install starts with: "Mine" (v2's look, docs/v2/Spec.md §14).
const Default = "5BD84CA3-0593-46F5-80DF-E444D413BAE5"

// Folder is the folder of the user's own themes in the data directory.
const Folder = "themes"

// Info names a theme for the picker.
type Info struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Custom: a file in the themes folder (not built in).
	Custom bool `json:"custom,omitempty"`
}

// Theme is a theme file's content.
type Theme struct {
	Info
	// Data is the file as it is (the frontend reads it).
	Data json.RawMessage `json:"data"`
}

// header is what Go reads of a theme file.
type header struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Options struct {
		Material    *string `json:"material"`
		UseMaterial *bool   `json:"useMaterial"`
		Appearance  string  `json:"appearance"`
	} `json:"options"`
	CornerRadii struct {
		Panel *float64 `json:"panel"`
	} `json:"cornerRadii"`
}

func parse(b []byte) (header, error) {
	var h header
	if err := json.Unmarshal(b, &h); err != nil {
		return h, err
	}
	if h.ID == "" || h.Name == "" {
		return h, errors.New("no id or name")
	}
	return h, nil
}

// Look is what the native windows need of a theme.
type Look struct {
	// Material is the panel's vibrancy ("ultraThin" … "ultraThick"), "" none.
	Material string
	// Appearance is "dark", "light" or "" (the system's).
	Appearance string
	// Radius is the panel's corner radius.
	Radius float64
}

// Look reads the theme's native look, with v1's defaults: no material key means
// "regular" (or the legacy useMaterial), "none" none.
func (t Theme) Look() Look {
	h, _ := parse(t.Data)
	l := Look{Material: "regular", Radius: 14}
	switch {
	case h.Options.Material != nil:
		l.Material = *h.Options.Material
	case h.Options.UseMaterial != nil && !*h.Options.UseMaterial:
		l.Material = ""
	}
	if l.Material == "none" {
		l.Material = ""
	}
	switch h.Options.Appearance {
	case "light", "dark":
		l.Appearance = h.Options.Appearance
	case "":
		l.Appearance = "dark"
	}
	if h.CornerRadii.Panel != nil {
		l.Radius = *h.CornerRadii.Panel
	}
	return l
}

// Dir is the themes folder in dataDir ("" when there's none).
func Dir(dataDir string) string {
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, Folder)
}

// All returns the built-in themes and those in dir, by name as in v1; a file
// with a built-in's id (or another file's) is skipped.
func All(dir string) []Theme {
	var out []Theme
	seen := map[string]bool{}
	add := func(b []byte, custom bool, from string) {
		h, err := parse(b)
		if err != nil {
			log.Printf("themes: %s: %v", from, err)
			return
		}
		if seen[h.ID] {
			return
		}
		seen[h.ID] = true
		out = append(out, Theme{Info: Info{ID: h.ID, Name: h.Name, Custom: custom}, Data: bytes.TrimSpace(b)})
	}
	files, _ := fs.Glob(builtin, "builtin/*.json")
	for _, f := range files {
		b, _ := builtin.ReadFile(f)
		add(b, false, f)
	}
	if dir != "" {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() || filepath.Ext(e.Name()) != ".json" || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			p := filepath.Join(dir, e.Name())
			if b, err := os.ReadFile(p); err == nil {
				add(b, true, p)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Theme) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}

// Get returns the theme id from dir, or Default when there's no such theme (deleted, a typo).
func Get(dir, id string) Theme {
	all := All(dir)
	var def Theme
	for _, t := range all {
		if t.ID == id {
			return t
		}
		if t.ID == Default {
			def = t
		}
	}
	return def
}

// IsBuiltin: id is a built-in theme's.
func IsBuiltin(id string) bool {
	return slices.ContainsFunc(All(""), func(t Theme) bool { return t.ID == id })
}
