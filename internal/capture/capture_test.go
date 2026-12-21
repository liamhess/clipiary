package capture

import (
	"bytes"
	"image"
	"image/png"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

type fakePB struct {
	mu    sync.Mutex
	n     int
	clip  Clip
	rich  bool
	reads int // full reads (Read, not ReadText)
}

func (f *fakePB) ChangeCount() int { f.mu.Lock(); defer f.mu.Unlock(); return f.n }
func (f *fakePB) Read(rich bool) Clip {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rich = rich
	f.reads++
	c := f.clip
	c.ChangeCount = f.n
	if !rich {
		c.RTF, c.HTML = nil, ""
	}
	return c
}
func (f *fakePB) ReadText() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.clip.Text, f.clip.HasText
}
func (f *fakePB) Write(text string, rtf []byte, html string, png []byte) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	f.clip = Clip{HasText: png == nil, Text: text, RTF: rtf, HTML: html, PNG: png}
	return f.n
}
func (f *fakePB) copy(c Clip) { f.mu.Lock(); f.n++; f.clip = c; f.mu.Unlock() }

func setup(t *testing.T) (*Capture, *fakePB, *string) {
	t.Helper()
	pb := &fakePB{}
	front := "com.apple.Safari"
	c := &Capture{
		Pasteboard: pb, History: history.Open(t.TempDir()), Settings: settings.Open(""),
		Frontmost: func() (string, string) { return front, "Safari" },
		Now:       func() time.Time { return time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC) },
	}
	c.Start()
	return c, pb, &front
}

func texts(c *Capture) []string {
	var out []string
	for _, it := range c.History.Snapshot() {
		out = append(out, it.Text)
	}
	return out
}

func TestCapturesText(t *testing.T) {
	c, pb, front := setup(t)
	c.Poll() // nothing changed
	pb.copy(Clip{HasText: true, Text: "  hello\n", RTF: []byte("{\\rtf1}"), HTML: "<b>hello</b>"})
	c.Poll()
	c.Poll()                                    // the same change once
	pb.copy(Clip{HasText: true, Text: " \n\t"}) // whitespace only
	c.Poll()
	*front = "com.apple.Terminal"
	pb.copy(Clip{HasText: true, Text: "ls -la"})
	c.Poll()
	got := c.History.Snapshot()
	if !slices.Equal(texts(c), []string{"ls -la", "  hello\n"}) {
		t.Fatal(texts(c))
	}
	if !got[0].Monospace || got[0].BundleID != "com.apple.Terminal" || got[1].Monospace {
		t.Fatal("monospace from terminals")
	}
	if string(got[1].RTFData) != "{\\rtf1}" || got[1].HTMLData != "<b>hello</b>" || got[1].AppName != "Safari" {
		t.Fatalf("%+v", got[1])
	}
}

func TestSkips(t *testing.T) {
	c, pb, front := setup(t)
	pb.copy(Clip{HasText: true, Text: "secret", Types: []string{"public.utf8-plain-text", "org.nspasteboard.ConcealedType"}})
	c.Poll()
	c.Settings.Update(func(s *settings.Settings) { s.IgnoredBundleIDs = []string{"com.1password"} })
	*front = "com.1password"
	pb.copy(Clip{HasText: true, Text: "ignored"})
	c.Poll()
	*front = "x"
	c.Settings.Update(func(s *settings.Settings) { s.ClipboardMonitoringEnabled = false })
	pb.copy(Clip{HasText: true, Text: "off"})
	c.Poll()
	c.Settings.Update(func(s *settings.Settings) { s.ClipboardMonitoringEnabled = true; s.IsRichTextCaptureEnabled = false })
	pb.copy(Clip{HasText: true, Text: "plain", RTF: []byte("r")})
	c.Poll()
	if !slices.Equal(texts(c), []string{"plain"}) || c.History.Snapshot()[0].RTFData != nil {
		t.Fatal(texts(c))
	}
}

func TestOwnWritesNotCaptured(t *testing.T) {
	c, pb, _ := setup(t)
	pb.copy(Clip{HasText: true, Text: "a"})
	c.Poll()
	it := c.History.Snapshot()[0]
	if err := c.Restore(it, Rich, nil); err != nil {
		t.Fatal(err)
	}
	c.Poll()
	pb.copy(Clip{HasText: true, Text: "a"}) // the user copies it again: a capture (moves up)
	c.Poll()
	if c.History.Len() != 1 {
		t.Fatal(texts(c))
	}
}

func TestCapturesImages(t *testing.T) {
	c, pb, _ := setup(t)
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 3, 2)))
	pb.copy(Clip{PNG: buf.Bytes()})
	c.Poll()
	pb.copy(Clip{PNG: buf.Bytes()}) // the same image again: one item
	c.Poll()
	got := c.History.Snapshot()
	if len(got) != 1 || got[0].Text != "Image 3×2" || !got[0].IsImage() || len(got[0].ImageHash) != 64 {
		t.Fatalf("%+v", got)
	}
	var restored []byte
	if err := c.Restore(got[0], Plain, func(string) ([]byte, error) { return buf.Bytes(), nil }); err != nil {
		t.Fatal(err)
	}
	restored = pb.clip.PNG
	if !bytes.Equal(restored, buf.Bytes()) {
		t.Fatal("image not restored")
	}
}

func TestRestoreFormats(t *testing.T) {
	c, pb, _ := setup(t)
	it := &history.Item{Text: "hello", RTFData: []byte("{\\rtf1 h\xe9}"), HTMLData: ""}
	c.Restore(it, Plain, nil)
	if pb.clip.RTF != nil || pb.clip.Text != "hello" {
		t.Fatal("plain")
	}
	c.Restore(it, Rich, nil)
	if string(pb.clip.RTF) != "{\\rtf1 h\xe9}" {
		t.Fatal("rich")
	}
	c.Restore(it, RawSource, nil)
	if pb.clip.Text != "{\\rtf1 hé}" {
		t.Fatalf("raw %q", pb.clip.Text)
	}
	it.HTMLData = "<p>hello</p>"
	c.Restore(it, RawSource, nil)
	if pb.clip.Text != "<p>hello</p>" {
		t.Fatal("raw html")
	}
}
