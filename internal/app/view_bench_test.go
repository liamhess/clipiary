package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/liamhess/clipiary/internal/history"
)

// BenchmarkView: a keystroke's search (with its answer's JSON) in a large
// history: 5000 items of 2 KB, every 100th of 500 KB, the matches at their ends.
func BenchmarkView(b *testing.B) {
	a := Build(Options{Window: &fakeWindow{}, Emit: &events{}, Pasteboard: &FakePasteboard{}, System: &FakeSystem{}, HotKeys: &FakeHotKeys{}, Frontmost: func() (string, string) { return "", "" }})
	items := make([]*history.Item, 5000)
	for i := range items {
		n := 40
		if i%100 == 0 {
			n = 10_000
		}
		it := map[string]any{
			"id": fmt.Sprint(i), "source": "clipboard", "appName": "Terminal", "createdAt": time.Unix(int64(i), 0),
			"text": strings.Repeat("    some Line of a longer text, with words in it\n", n) + "  the Needle: 30\n  and Another one\n",
		}
		raw, _ := json.Marshal(it)
		items[i] = &history.Item{}
		if err := json.Unmarshal(raw, items[i]); err != nil {
			b.Fatal(err)
		}
	}
	a.History.Replace(items)
	for _, q := range []string{"", "line", "needle", "needle another", "nowhere"} {
		b.Run("q="+q, func(b *testing.B) {
			for b.Loop() {
				v := a.View(HistoryTab, q, 200, 24)
				if _, err := json.Marshal(v); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
