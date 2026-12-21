package themes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltins(t *testing.T) {
	all := All("")
	if len(all) != 17 {
		t.Fatalf("%d built-in themes, want v1's 12, Mine and kubewing's 4", len(all))
	}
	for i, th := range all {
		if th.Custom || len(th.Data) == 0 {
			t.Errorf("%s: custom %v, %d bytes", th.ID, th.Custom, len(th.Data))
		}
		if i > 0 && strings.ToLower(all[i-1].Name) > strings.ToLower(th.Name) {
			t.Errorf("not sorted by name: %s before %s", all[i-1].Name, th.Name)
		}
	}
	if Get("", Default).Name != "Mine" {
		t.Errorf("the default isn't Mine")
	}
	if got := Get("", "no such theme").ID; got != Default {
		t.Errorf("an unknown theme gives %q, want the default", got)
	}
}

func TestLook(t *testing.T) {
	for id, want := range map[string]Look{
		Default:       {Material: "", Appearance: "dark", Radius: 14},
		"default":     {Material: "regular", Appearance: "dark", Radius: 14},
		"macos-light": {Material: "regular", Appearance: "light", Radius: 14},
		"metal":       {Material: "ultraThin", Appearance: "dark", Radius: 14},
		"sci-fi":      {Material: "", Appearance: "dark", Radius: 8},
	} {
		if got := Get("", id).Look(); got != want {
			t.Errorf("%s: %+v, want %+v", id, got, want)
		}
	}
	// v1's defaults: no material key = regular, the legacy useMaterial, no appearance = dark
	for data, want := range map[string]Look{
		`{"id":"a","name":"A"}`:                                   {Material: "regular", Appearance: "dark", Radius: 14},
		`{"id":"a","name":"A","options":{"useMaterial":false}}`:   {Material: "", Appearance: "dark", Radius: 14},
		`{"id":"a","name":"A","options":{"appearance":"system"}}`: {Material: "regular", Appearance: "", Radius: 14},
	} {
		if got := (Theme{Data: []byte(data)}).Look(); got != want {
			t.Errorf("%s: %+v, want %+v", data, got, want)
		}
	}
}

func TestCustomAndImport(t *testing.T) {
	v1 := t.TempDir()
	write := func(dir, name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(v1, "nebula.json", `{"id":"nebula","name":"Nebula"}`)
	write(v1, "default.json", `{"id":"default","name":"Default (v1's copy)"}`)
	write(v1, "Mine.json", `{"id":"`+Default+`","name":"Mine"}`)
	write(v1, "broken.json", `{`)
	write(v1, "wood.jpg", "jpeg")
	dir := filepath.Join(t.TempDir(), Folder)
	n, err := Import(v1, dir)
	if err != nil || n != 1 {
		t.Fatalf("imported %d (%v), want nebula only", n, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "nebula.json")); err != nil {
		t.Fatal(err)
	}
	// once: a theme removed afterwards stays removed
	os.Remove(filepath.Join(dir, "nebula.json"))
	if n, _ := Import(v1, dir); n != 0 {
		t.Errorf("imported again: %d", n)
	}
	write(dir, "mine.json", `{"id":"mine","name":"my theme"}`)
	write(dir, "clash.json", `{"id":"rose","name":"Not Rose"}`)
	got := Get(dir, "mine")
	if !got.Custom || got.Name != "my theme" {
		t.Errorf("custom theme: %+v", got.Info)
	}
	if Get(dir, "rose").Name != "Rose" {
		t.Errorf("a custom file replaced a built-in")
	}
}
