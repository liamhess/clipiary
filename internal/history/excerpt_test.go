package history

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func excerpt(it *Item, query string, width, lines int) []string {
	it.normalize()
	terms := Terms(query)
	at := make([]int, len(terms))
	if !it.Find(terms, at) {
		return []string{"no match"}
	}
	return it.Excerpt(terms, at, width, lines)
}

func TestExcerpt(t *testing.T) {
	yaml := "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: api-server\nspec:\n    timeoutSeconds: 30\n    Retries: 5\n"
	long := strings.Repeat("word ", 100) + "the Needle is here " + strings.Repeat("more ", 100)
	for _, c := range []struct {
		name, text, query string
		width, lines      int
		want              []string
	}{
		{"visible", yaml, "deployment", 24, 2, nil},
		{"no search", yaml, "", 24, 2, nil},
		{"no width", yaml, "retries", 0, 2, nil},
		{"hidden: its line, without the indentation", yaml, "timeout", 24, 2, []string{"timeoutSeconds: 30"}},
		{"as the text writes it", yaml, "RETRIES", 24, 2, []string{"Retries: 5"}},
		{"one visible in the first line, one hidden", yaml, "apps retries", 24, 2, []string{"Retries: 5"}},
		{"the last line's terms are replaced too", yaml, "deployment retries", 24, 2, []string{"…Deployment", "Retries: 5"}},
		{"more lines show more", yaml, "server", 24, 4, nil},
		{"one line", yaml, "deployment", 24, 1, []string{"kind: Deployment"}},
		{"both on one line", yaml, "30 timeout", 24, 2, []string{"timeoutSeconds: 30"}},
		{"two lines", yaml, "retries timeout", 30, 2, []string{"timeoutSeconds:…", "Retries: 5"}},
		{"app name only", yaml, "terminal", 24, 2, nil},
		{"far into a long line", long, "needle", 24, 2, []string{"…the Needle is here more more more more more more…"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := excerpt(&Item{Text: c.text, AppName: "Terminal"}, c.query, c.width, c.lines)
			if !slices.Equal(got, c.want) {
				t.Fatalf("%q, want %q", got, c.want)
			}
		})
	}
}

// Every hidden term is in the excerpt (up to two pieces), whatever the letters' lengths.
func TestExcerptUnicode(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("İstanbul K ", 60) + "\n\tüber Größe Needle 日本語\n",
		strings.Repeat("日本語", 200) + "Needle" + strings.Repeat("日本語", 200),
		strings.Repeat("a\xff", 300) + " Needle \xff",
		strings.Repeat("x", 5000) + "Needle",
		strings.Repeat(" ", 5000) + "a" + strings.Repeat(" ", 5000) + "Needle",
	} {
		for width := 1; width < 60; width++ {
			got := excerpt(&Item{Text: text}, "needle", width, 2)
			if len(got) == 0 || !strings.Contains(strings.ToLower(strings.Join(got, "|")), "needle") {
				t.Fatalf("width %d: %q", width, got)
			}
			if !strings.Contains(text, "\xff") && !utf8.ValidString(got[0]) {
				t.Fatalf("cut within a character: %q", got)
			}
		}
	}
}

func FuzzExcerpt(f *testing.F) {
	f.Add("some text\nwith lines", "lines so", 5, 2)
	f.Fuzz(func(t *testing.T, text, query string, width, lines int) {
		excerpt(&Item{Text: text, AppName: "App"}, query, width%200, lines%5)
	})
}
