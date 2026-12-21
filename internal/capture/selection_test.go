package capture

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

type fakeAX struct {
	mu       sync.Mutex
	app      App
	sel      Selection
	trusted  bool
	pb       *fakePB
	ankiText string
	attached []int
}

func (f *fakeAX) Trusted() bool          { return f.trusted }
func (f *fakeAX) Frontmost() App         { f.mu.Lock(); defer f.mu.Unlock(); return f.app }
func (f *fakeAX) Attach(pid int)         { f.attached = append(f.attached, pid) }
func (f *fakeAX) ActivateThirdParty(int) {}
func (f *fakeAX) Read(int) Selection     { f.mu.Lock(); defer f.mu.Unlock(); return f.sel }
func (f *fakeAX) PostCopy()              { f.pb.copy(Clip{HasText: true, Text: f.ankiText}) }
func (f *fakeAX) selectText(t string) {
	f.mu.Lock()
	f.sel = Selection{HasText: true, Text: t}
	f.mu.Unlock()
}

type cosEnv struct {
	c   *CopyOnSelect
	ax  *fakeAX
	pb  *fakePB
	now *time.Time
}

func newCOS(t *testing.T) cosEnv {
	c, pb, _ := setup(t)
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	c.Now = func() time.Time { return now }
	c.Settings.Update(func(s *settings.Settings) {
		s.CopyOnSelectEnabled = true
		s.CopyOnSelectSmartPasteEnabled = true
		s.CopyOnSelectBufferLimit = 2
	})
	ax := &fakeAX{app: App{PID: 42, BundleID: "com.apple.Safari", Name: "Safari"}, trusted: true, pb: pb}
	return cosEnv{c: &CopyOnSelect{Capture: c, AX: ax, Self: "dev.liamhess.clipiary"}, ax: ax, pb: pb, now: &now}
}

func (e cosEnv) step(d time.Duration) { *e.now = e.now.Add(d) }

func (e cosEnv) selectAndRefresh(t string) {
	e.ax.selectText(t)
	e.c.Refresh()
	e.step(time.Second)
}

func TestSelectionBecomesClipboardAndItem(t *testing.T) {
	e := newCOS(t)
	e.pb.copy(Clip{HasText: true, Text: "before", RTF: []byte("{\\rtf1 before}")})
	e.c.Capture.Poll()
	e.selectAndRefresh("selected words")
	if c := e.pb.Read(true); c.Text != "selected words" || c.RTF != nil {
		t.Fatalf("clipboard %+v", c)
	}
	e.c.Capture.Poll() // its own write: not captured as a clipboard item
	got := e.c.Capture.History.Snapshot()
	if len(got) != 2 || got[0].Source != history.FromCopyOnSelect || got[0].Text != "selected words" {
		t.Fatalf("%+v", got)
	}
}

func TestRegisterRules(t *testing.T) {
	e := newCOS(t)
	e.selectAndRefresh("x")    // shorter than 2
	e.selectAndRefresh("  y ") // trimmed: 1
	e.ax.selectText("first")
	e.c.Refresh()
	e.ax.selectText("second") // within the cooldown (350ms)
	e.step(100 * time.Millisecond)
	e.c.Refresh()
	e.step(time.Second)
	e.c.Refresh() // "second" after the cooldown
	e.step(time.Second)
	e.c.Refresh() // the same again: nothing
	e.ax.mu.Lock()
	e.ax.sel = Selection{Secure: true}
	e.ax.mu.Unlock()
	e.c.Refresh()
	e.ax.app = App{PID: 7, BundleID: "dev.liamhess.clipiary", Name: "Clipiary"}
	e.selectAndRefresh("in clipiary")
	e.ax.app = App{PID: 8, BundleID: "com.1password", Name: "1Password"}
	e.c.Capture.Settings.Update(func(s *settings.Settings) { s.IgnoredBundleIDs = []string{"com.1password"} })
	e.selectAndRefresh("ignored")
	if got := texts(e.c.Capture); !slices.Equal(got, []string{"second", "first"}) {
		t.Fatal(got)
	}
	e.c.Capture.Settings.Update(func(s *settings.Settings) { s.CopyOnSelectEnabled = false })
	e.ax.app = App{PID: 9, BundleID: "x"}
	e.selectAndRefresh("off")
	e.ax.trusted = false
	e.c.Capture.Settings.Update(func(s *settings.Settings) { s.CopyOnSelectEnabled = true })
	e.selectAndRefresh("untrusted")
	if got := texts(e.c.Capture); len(got) != 2 {
		t.Fatal(got)
	}
}

func TestGrowingSelectionMergesAndUnusedAreEvicted(t *testing.T) {
	e := newCOS(t)
	e.selectAndRefresh("hel")
	e.selectAndRefresh("hello")
	e.selectAndRefresh("hello world") // one item, growing
	if got := texts(e.c.Capture); !slices.Equal(got, []string{"hello world"}) {
		t.Fatal(got)
	}
	e.selectAndRefresh("other")
	e.selectAndRefresh("third")
	// keep 2 unused
	if got := texts(e.c.Capture); !slices.Equal(got, []string{"third", "other"}) {
		t.Fatal(got)
	}
	// a pasted one stays (⌘V while it's on the clipboard; counted right after)
	e.c.Capture.CommandV(true, func() Selection { return Selection{} })
	time.Sleep(50 * time.Millisecond)
	e.selectAndRefresh("fourth")
	e.selectAndRefresh("fifth")
	if got := texts(e.c.Capture); !slices.Equal(got, []string{"fifth", "fourth", "third"}) {
		t.Fatal(got)
	}
	if third := e.c.Capture.History.Snapshot()[2]; !third.WasPasted || third.PasteCount != 1 {
		t.Fatal(third)
	}
	// another app's selection doesn't merge
	e.ax.app = App{PID: 5, BundleID: "com.apple.Notes", Name: "Notes"}
	e.selectAndRefresh("fifth and more")
	if got := texts(e.c.Capture); got[0] != "fifth and more" || got[1] != "fifth" {
		t.Fatal(got)
	}
}

func TestSmartPaste(t *testing.T) {
	e := newCOS(t)
	e.pb.copy(Clip{HasText: true, Text: "what I copied", HTML: "<b>what I copied</b>"})
	e.c.Capture.Poll()
	e.selectAndRefresh("placeholder")
	// ⌘V over the selection: the clipboard from before comes back first
	e.c.Capture.CommandV(true, func() Selection { return Selection{HasText: true, Text: "placeholder"} })
	if c := e.pb.Read(true); c.Text != "what I copied" || c.HTML != "<b>what I copied</b>" {
		t.Fatalf("not restored: %+v", c)
	}
	e.c.Capture.Poll() // the restore isn't captured
	if n := e.c.Capture.History.Len(); n != 2 {
		t.Fatal(n)
	}
	// once only
	e.c.Capture.CommandV(true, func() Selection { return Selection{HasText: true, Text: "placeholder"} })
	if c := e.pb.Read(false); c.Text != "what I copied" {
		t.Fatal(c)
	}
}

func TestNoSmartPaste(t *testing.T) {
	cases := map[string]func(e cosEnv){
		"pasting elsewhere": func(e cosEnv) {
			e.c.Capture.CommandV(true, func() Selection { return Selection{HasText: true, Text: "something else"} })
		},
		"copied since": func(e cosEnv) {
			e.pb.copy(Clip{HasText: true, Text: "placeholder"})
			e.c.Capture.CommandV(true, func() Selection { return Selection{HasText: true, Text: "placeholder"} })
		},
		"smart paste off": func(e cosEnv) {
			e.c.Capture.Settings.Update(func(s *settings.Settings) { s.CopyOnSelectSmartPasteEnabled = false })
			e.c.Capture.CommandV(true, func() Selection { return Selection{HasText: true, Text: "placeholder"} })
		},
		"too late (the monitor)": func(e cosEnv) {
			e.c.Capture.CommandV(false, func() Selection { return Selection{HasText: true, Text: "placeholder"} })
		},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			e := newCOS(t)
			e.pb.copy(Clip{HasText: true, Text: "what I copied"})
			e.c.Capture.Poll()
			e.selectAndRefresh("placeholder")
			f(e)
			if c := e.pb.Read(false); c.Text != "placeholder" {
				t.Fatalf("restored: %+v", c)
			}
		})
	}
}

// ⌘V waits on CommandV (the event tap): with an image on the clipboard it
// mustn't do a full read, which turns the image into a PNG.
func TestCommandVReadsOnlyText(t *testing.T) {
	e := newCOS(t)
	e.selectAndRefresh("placeholder")
	e.pb.copy(Clip{PNG: []byte("an image")})
	e.pb.mu.Lock()
	e.pb.reads = 0
	e.pb.mu.Unlock()
	e.c.Capture.CommandV(true, func() Selection { return Selection{HasText: true, Text: "placeholder"} })
	e.pb.mu.Lock()
	defer e.pb.mu.Unlock()
	if e.pb.reads != 0 {
		t.Fatalf("%d full reads", e.pb.reads)
	}
}

func TestAnkiFallback(t *testing.T) {
	e := newCOS(t)
	e.ax.app = App{PID: 3, BundleID: "net.ankiweb.dtop", Name: "Anki"}
	e.ax.ankiText = "front of the card"
	e.ax.mu.Lock()
	e.ax.sel = Selection{} // nothing readable
	e.ax.mu.Unlock()
	e.c.Refresh()
	e.c.Capture.Poll() // ⌘C's copy isn't captured a second time
	got := e.c.Capture.History.Snapshot()
	if len(got) != 1 || got[0].Text != "front of the card" || got[0].Source != history.FromCopyOnSelect {
		t.Fatalf("%+v", got)
	}
}

func TestClipiaryItselfIsNotWatched(t *testing.T) {
	e := newCOS(t)
	e.c.FrontmostChanged()
	e.ax.app = App{PID: 7, BundleID: "dev.liamhess.clipiary", Name: "Clipiary"}
	e.c.FrontmostChanged()
	if !slices.Equal(e.ax.attached, []int{42, 0}) {
		t.Fatal(e.ax.attached)
	}
}
