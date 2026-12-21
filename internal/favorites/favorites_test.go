package favorites

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseV1(t *testing.T) {
	c, err := Parse([]byte(`{"favorites":[{"name":"Shell","entries":["ls -la",{"text":"kubectl get po","monospace":true}]},{"name":"Clips"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Favorites) != 2 || c.Favorites[0].Entries[0].Text != "ls -la" || !c.Favorites[0].Entries[1].Monospace {
		t.Fatalf("%+v", c)
	}
}

func TestOpenDefaultsAndEnsure(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if !slices.Equal(s.Names(), []string{"Favorites"}) {
		t.Fatal(s.Names())
	}
	if _, err := os.Stat(filepath.Join(dir, File)); err == nil {
		t.Fatal("default saved")
	}
	if err := s.Set([]Tab{{Name: " Snippets "}, {Name: "Clips"}, {Name: "Clips"}, {Name: ""}}); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureTabs([]string{"Clips", "Shell"}); err != nil {
		t.Fatal(err)
	}
	if got := Open(dir).Names(); !slices.Equal(got, []string{"Snippets", "Clips", "Shell"}) {
		t.Fatal(got)
	}
}
