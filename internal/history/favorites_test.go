package history

import (
	"slices"
	"testing"
)

func tabTexts(s *Store, tab string) []string {
	var out []string
	s.Read(func([]*Item, uint64) {
		for _, it := range s.tabItems(tab) {
			if it.IsSeparator {
				out = append(out, "--"+it.Text)
			} else {
				out = append(out, it.Text)
			}
		}
	})
	return out
}

func TestToggleRenameRemoveTab(t *testing.T) {
	s := Open("")
	a := item("a", "x", 1)
	s.Add(a, 10)
	s.ToggleTab(a.ID, "F")
	s.ToggleTab(a.ID, "G")
	if got, _ := s.Get(a.ID); !slices.Equal(got.FavoriteTabs, []string{"F", "G"}) {
		t.Fatal(got.FavoriteTabs)
	}
	s.RenameTab("G", "F") // into an existing name: one
	if got, _ := s.Get(a.ID); !slices.Equal(got.FavoriteTabs, []string{"F"}) {
		t.Fatal(got.FavoriteTabs)
	}
	sep := s.InsertSeparator(a.ID, "F")
	s.RemoveTab("F")
	if got, _ := s.Get(a.ID); got.IsFavorite() {
		t.Fatal("still in F")
	}
	if _, ok := s.Get(sep.ID); ok {
		t.Fatal("the tab's separator stayed")
	}
	s.ToggleTab(a.ID, "F")
	s.ToggleTab(a.ID, "F")
	if got, _ := s.Get(a.ID); got.IsFavorite() {
		t.Fatal("toggle twice")
	}
}

func TestSeparatorsAndReorder(t *testing.T) {
	s := Open("")
	for i, txt := range []string{"c", "b", "a"} { // a newest
		s.Add(item(txt, "x", i, "F"), 100)
	}
	if got := tabTexts(s, "F"); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatal(got)
	}
	a := s.Snapshot()[0]
	sep := s.InsertSeparator(a.ID, "F")
	if got := tabTexts(s, "F"); !slices.Equal(got, []string{"a", "--", "b", "c"}) {
		t.Fatal(got)
	}
	s.Edit(sep.ID, func(it *Item) bool { it.Text = "Group"; return true })
	// c to the top, a to the end
	var c *Item
	for _, it := range s.Snapshot() {
		if it.Text == "c" {
			c = it
		}
	}
	s.MoveItem(c.ID, "F", 0)
	s.MoveItem(a.ID, "F", 4)
	if got := tabTexts(s, "F"); !slices.Equal(got, []string{"c", "--Group", "b", "a"}) {
		t.Fatal(got)
	}
	// moving down by one: to = from+2 in v1's terms (insert before the item after the next)
	s.MoveItem(c.ID, "F", 2)
	if got := tabTexts(s, "F"); !slices.Equal(got, []string{"--Group", "c", "b", "a"}) {
		t.Fatal(got)
	}
	// History's order is untouched
	if got := texts(s); got[0] != "" && got[1] != "a" {
		t.Fatal(got)
	}
}

func TestSeedEntries(t *testing.T) {
	s := Open("")
	s.Add(item("ls -la", "x", 1), 10)
	s.SeedEntries("Shell", []Seed{{Text: " ls -la ", Monospace: true}, {Text: "kubectl get po"}, {Text: "  "}})
	s.SeedEntries("Shell", []Seed{{Text: "kubectl get po"}}) // again: nothing new
	if got := tabTexts(s, "Shell"); len(got) != 2 {
		t.Fatal(got)
	}
	if s.Len() != 2 {
		t.Fatal(s.Len())
	}
	for _, it := range s.Snapshot() {
		if it.Text == "ls -la" && !it.Monospace {
			t.Fatal("monospace not applied")
		}
		if it.Text == "kubectl get po" && (it.AppName != "Config" || it.Source != FromConfig) {
			t.Fatal(it)
		}
	}
}
