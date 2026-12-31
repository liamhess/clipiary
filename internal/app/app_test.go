package app

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

type fakeWindow struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeWindow) add(s string) { f.mu.Lock(); f.calls = append(f.calls, s); f.mu.Unlock() }
func (f *fakeWindow) ShowPanel(w, h int) {
	f.add("show " + itoa(w) + "x" + itoa(h))
}
func (f *fakeWindow) HidePanel()                      { f.add("hide") }
func (f *fakeWindow) ShowPreview(r Rect, w, h int)    { f.add("preview " + itoa(w) + "x" + itoa(h)) }
func (f *fakeWindow) HidePreview()                    { f.add("hide preview") }
func (f *fakeWindow) SetStatusItemState(h, d bool)    {}
func (f *fakeWindow) ShowStatusMenu(withUpdates bool) { f.add("menu") }

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

type events struct {
	mu  sync.Mutex
	got []string
}

func (e *events) Emit(name string, data any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	b, _ := json.Marshal(data)
	e.got = append(e.got, name+" "+string(b))
}

func newTestApp() (*App, *fakeWindow, *events) {
	ev := &events{}
	win := &fakeWindow{}
	a := Build(Options{Window: win, Emit: ev, Pasteboard: &FakePasteboard{}, System: &FakeSystem{}, HotKeys: &FakeHotKeys{}, Frontmost: func() (string, string) { return "com.apple.Terminal", "Terminal" }})
	a.Capture.Start()
	return a, win, ev
}

func TestPanelToggleAndFocus(t *testing.T) {
	a, win, ev := newTestApp()
	a.Panel.Toggle()
	a.Panel.LostFocus()
	a.Panel.Show()
	a.KeepPanelOpen("update", true)
	a.Panel.LostFocus() // kept open
	a.KeepPanelOpen("update", false)
	a.Panel.Toggle()
	a.Panel.Hide() // already hidden: nothing
	if want := []string{"show 376x600", "hide", "show 376x600", "hide"}; !slices.Equal(win.calls, want) {
		t.Fatalf("calls %v", win.calls)
	}
	want := []string{
		`cl:panel {"open":true,"opened":1}`, `cl:panel {"open":false,"opened":1}`,
		`cl:panel {"open":true,"opened":2}`, `cl:panel {"open":false,"opened":2}`,
	}
	if !slices.Equal(ev.got, want) {
		t.Fatalf("events %v", ev.got)
	}
}

func TestPanelResizedSaved(t *testing.T) {
	a, win, _ := newTestApp()
	a.Panel.Resized(500, 700)
	a.Panel.Show()
	if win.calls[0] != "show 500x700" {
		t.Fatalf("%v", win.calls)
	}
	a.Panel.Resized(5000, 10) // clamped
	if s := a.GetSettings(); s.PanelWidth != 800 || s.PanelHeight != 400 {
		t.Fatalf("%+v", s)
	}
}

// The settings window saves its whole copy of the settings: a resize it didn't hear of would be undone.
func TestPanelResizedEmitsSettings(t *testing.T) {
	a, _, ev := newTestApp()
	a.Panel.Resized(500, 700)
	if len(ev.got) != 1 || !strings.HasPrefix(ev.got[0], SettingsEvent) || !strings.Contains(ev.got[0], `"panelWidth":500`) {
		t.Fatalf("%v", ev.got)
	}
}

func TestSetSettingsEmits(t *testing.T) {
	a, _, ev := newTestApp()
	s := a.GetSettings()
	s.HistoryLimit = 50
	if got, err := a.SetSettings(s); err != nil || got.HistoryLimit != 50 {
		t.Fatal(got, err)
	}
	if len(ev.got) != 1 || ev.got[0][:len(SettingsEvent)] != SettingsEvent {
		t.Fatalf("%v", ev.got)
	}
}

func TestOpenURLOnlyWeb(t *testing.T) {
	a, _, _ := newTestApp()
	var opened string
	a.OpenURLFn = func(u string) error { opened = u; return nil }
	for _, bad := range []string{"file:///etc/passwd", "javascript:alert(1)", "https://", "x"} {
		if err := a.OpenURL(bad); err == nil {
			t.Errorf("%q opened", bad)
		}
	}
	if err := a.OpenURL("https://github.com/liamhess/clipiary"); err != nil || opened == "" {
		t.Fatal(err)
	}
}

// Every bound method is callable through the WebSocket transport's dispatch
// (as through Wails' Call.ByName) with zero-value arguments: none needs
// something only Wails would pass.
func TestEveryMethodDispatches(t *testing.T) {
	a, _, _ := newTestApp()
	skip := map[string]bool{"StartUpdater": true, "WatchPermissions": true, "Assets": true, "HotKey": true, "RegisterHotKeys": true}
	typ := reflect.TypeOf(a)
	for i := range typ.NumMethod() {
		m := typ.Method(i)
		if skip[m.Name] {
			continue
		}
		var args []json.RawMessage
		for j := 1; j < m.Type.NumIn(); j++ {
			in := m.Type.In(j)
			if in == reflect.TypeFor[context.Context]() {
				continue
			}
			b, _ := json.Marshal(reflect.Zero(in).Interface())
			args = append(args, b)
		}
		if _, err := bridge.Dispatch(context.Background(), a, m.Name, args); err != nil && !expectedErr(m.Name) {
			t.Errorf("%s: %v", m.Name, err)
		}
	}
}

func expectedErr(name string) bool {
	return slices.Contains([]string{"CheckUpdate", "InstallUpdate", "OpenURL", "Copy", "Paste", "ItemPreview", "AddTab", "RenameTab", "MoveTab", "DeleteTab", "ToggleFavorite", "ItemDetails", "SetItemText", "SetItemShortcut", "ShortcutConflict"}, name)
}

func TestViewAndCopy(t *testing.T) {
	a, _, ev := newTestApp()
	pb := a.Capture.Pasteboard.(*FakePasteboard)
	for _, txt := range []string{"kubectl get pods", "hello world", "kubectl annotate"} {
		pb.Copy(capture.Clip{HasText: true, Text: txt})
		a.Capture.Poll()
	}
	if err := a.Favorites.Set([]favorites.Tab{{Name: "Snippets"}}); err != nil {
		t.Fatal(err)
	}
	v := a.View(HistoryTab, "kube", 1, 0)
	if v.Total != 2 || len(v.Rows) != 1 || v.Rows[0].Text != "kubectl annotate" || !v.Rows[0].Monospace {
		t.Fatalf("%+v", v)
	}
	if !slices.Equal(v.Tabs, []TabCount{{"History", 2}, {"Snippets", 0}}) {
		t.Fatalf("%+v", v.Tabs)
	}
	if err := a.Copy(v.Rows[0].ID, true); err != nil || pb.Contents().Text != "kubectl annotate" {
		t.Fatal(err)
	}
	a.Capture.Poll() // its own write: no new item
	if a.History.Len() != 3 {
		t.Fatal(a.History.Len())
	}
	if !slices.ContainsFunc(ev.got, func(e string) bool { return len(e) > len(HistoryEvent) && e[:len(HistoryEvent)] == HistoryEvent }) {
		t.Fatal("no history event")
	}
	a.ClearHistory()
	if a.View(HistoryTab, "", 10, 0).Total != 0 {
		t.Fatal("not cleared")
	}
}

func TestViewMatch(t *testing.T) {
	a, _, _ := newTestApp()
	copyIn(a, "short needle", strings.Repeat("a line\n", 100)+"  the Needle: 30\n")
	if err := a.Favorites.Set([]favorites.Tab{{Name: "Snippets"}}); err != nil {
		t.Fatal(err)
	}
	if err := a.ToggleFavorite(a.View(HistoryTab, "", 1, 0).Rows[0].ID, "Snippets"); err != nil {
		t.Fatal(err)
	}
	want := []string{"the Needle: 30"}
	v := a.View(HistoryTab, "needle", 10, 24)
	if len(v.Rows) != 2 || !slices.Equal(v.Rows[0].Match, want) || v.Rows[1].Match != nil {
		t.Fatalf("%+v", v.Rows)
	}
	if v := a.View("Snippets", "needle", 10, 24); len(v.Rows) != 1 || !slices.Equal(v.Rows[0].Match, want) {
		t.Fatalf("favorite tab: %+v", v.Rows)
	}
	if v := a.View(HistoryTab, "", 10, 24); v.Rows[0].Match != nil {
		t.Fatalf("without a search: %+v", v.Rows)
	}
}

func TestLimitChangeTrims(t *testing.T) {
	a, _, _ := newTestApp()
	pb := a.Capture.Pasteboard.(*FakePasteboard)
	for i := range 60 {
		pb.Copy(capture.Clip{HasText: true, Text: itoa(i)})
		a.Capture.Poll()
	}
	s := a.GetSettings()
	s.HistoryLimit = 50
	a.SetSettings(s)
	if a.History.Len() != 50 {
		t.Fatal(a.History.Len())
	}
}

func copyIn(a *App, texts ...string) {
	pb := a.Capture.Pasteboard.(*FakePasteboard)
	for _, t := range texts {
		pb.Copy(capture.Clip{HasText: true, Text: t, RTF: []byte("{\\rtf1 " + t + "}")})
		a.Capture.Poll()
	}
}

func TestPaste(t *testing.T) {
	a, win, _ := newTestApp()
	sys := a.System.(*FakeSystem)
	pb := a.Capture.Pasteboard.(*FakePasteboard)
	copyIn(a, "older", "newer")
	a.Panel.Show()
	older := a.View(HistoryTab, "older", 1, 0).Rows[0]
	if err := a.Paste(older.ID, "default"); err != nil {
		t.Fatal(err)
	}
	if c := pb.Contents(); c.Text != "older" || c.RTF == nil {
		t.Fatalf("rich by default: %+v", c)
	}
	v := a.View(HistoryTab, "", 10, 0)
	if v.Rows[0].ID != older.ID || v.Rows[0].PasteCount != 1 {
		t.Fatalf("not moved to the top or not counted: %+v", v.Rows[0])
	}
	if a.Panel.State().Open || win.calls[len(win.calls)-1] != "hide" {
		t.Fatal("panel still open")
	}
	time.Sleep(pasteDelay + 100*time.Millisecond)
	if sys.PasteCount() != 1 {
		t.Fatal("no ⌘V")
	}
	// alt: the other format; untrusted: on the clipboard only
	sys.Untrusted = true
	a.Paste(v.Rows[1].ID, "alt")
	if c := pb.Contents(); c.Text != "newer" || c.RTF != nil {
		t.Fatalf("alt is plain: %+v", c)
	}
	time.Sleep(pasteDelay + 100*time.Millisecond)
	if sys.PasteCount() != 1 {
		t.Fatal("⌘V without Accessibility")
	}
}

func TestPasteKeepsExemptTabsInPlace(t *testing.T) {
	a, _, _ := newTestApp()
	copyIn(a, "fav", "other")
	fav := a.View(HistoryTab, "fav", 1, 0).Rows[0]
	a.History.Replace(func() []*history.Item {
		items := a.History.Snapshot()
		for _, it := range items {
			if it.ID == fav.ID {
				it.FavoriteTabs = []string{"Clips"}
			}
		}
		return items
	}())
	s := a.GetSettings()
	s.MoveToTopSkipFavorites, s.MoveToTopSkipFavoriteTabs = true, []string{"Clips"}
	a.SetSettings(s)
	a.Paste(fav.ID, "plain")
	if v := a.View(HistoryTab, "", 10, 0); v.Rows[0].Text != "other" || v.Rows[1].PasteCount != 1 {
		t.Fatalf("%+v", v.Rows)
	}
}

func TestPreviewTruncates(t *testing.T) {
	a, _, _ := newTestApp()
	copyIn(a, strings.Repeat("ä", PreviewLimit+5))
	p, err := a.ItemPreview(a.View(HistoryTab, "", 1, 0).Rows[0].ID)
	if err != nil || !p.Truncated || len([]rune(p.FullText)) != PreviewLimit || p.Chars != PreviewLimit+5 {
		t.Fatal(err, p.Truncated, len([]rune(p.FullText)))
	}
}

func TestPreviewWindow(t *testing.T) {
	a, win, _ := newTestApp()
	a.Panel.Show()
	a.ShowPreview("x", Rect{Y: 10, H: 40})
	st := a.PreviewState()
	a.PreviewSized(st.Seq-1, 500, 300) // an older request's size: nothing
	a.ShowPreview("y", Rect{Y: 60, H: 40})
	a.PreviewSized(a.PreviewState().Seq, 500, 200)
	a.HidePanel() // the preview goes with the panel
	if want := []string{"show 376x600", "preview 500x200", "hide preview", "hide"}; !slices.Equal(win.calls, want) {
		t.Fatal(win.calls)
	}
	if a.PreviewState().ID != "" {
		t.Fatal("preview still on")
	}
}

func TestTabsAndFavorites(t *testing.T) {
	a, _, _ := newTestApp()
	copyIn(a, "x")
	id := a.View(HistoryTab, "", 1, 0).Rows[0].ID
	if _, err := a.AddTab(" Snippets "); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", " ", "Snippets", "Favorites"} {
		if _, err := a.AddTab(bad); err == nil {
			t.Errorf("%q added", bad)
		}
	}
	if err := a.ToggleFavorite(id, "Snippets"); err != nil {
		t.Fatal(err)
	}
	s := a.GetSettings()
	s.MoveToTopSkipFavorites, s.MoveToTopSkipFavoriteTabs = true, []string{"Snippets"}
	a.SetSettings(s)
	if _, err := a.RenameTab("Snippets", "Shell"); err != nil {
		t.Fatal(err)
	}
	if d, _ := a.ItemDetails(id); !slices.Equal(d.Tabs, []string{"Shell"}) || !slices.Equal(a.GetSettings().MoveToTopSkipFavoriteTabs, []string{"Shell"}) {
		t.Fatal(d.Tabs, a.GetSettings().MoveToTopSkipFavoriteTabs)
	}
	if err := a.MoveTab("Shell", -1); err != nil || !slices.Equal(a.Favorites.Names(), []string{"Shell", "Favorites"}) {
		t.Fatal(err, a.Favorites.Names())
	}
	if err := a.DeleteTab("Shell"); err != nil {
		t.Fatal(err)
	}
	if d, _ := a.ItemDetails(id); len(d.Tabs) != 0 || len(a.GetSettings().MoveToTopSkipFavoriteTabs) != 0 {
		t.Fatal("tab left behind")
	}
}

func TestSeededEntriesStay(t *testing.T) {
	a, _, _ := newTestApp()
	a.Favorites.Set([]favorites.Tab{{Name: "Shell", Entries: []favorites.Entry{{Text: "ls -la", Monospace: true}}}})
	Seed(a)
	Seed(a)
	v := a.View("Shell", "", 10, 0)
	if v.Total != 1 || !v.Rows[0].Monospace || v.Rows[0].AppName != "Config" {
		t.Fatalf("%+v", v)
	}
	if err := a.ToggleFavorite(v.Rows[0].ID, "Shell"); err == nil {
		t.Fatal("a seeded entry left its tab")
	}
	if d, _ := a.ItemDetails(v.Rows[0].ID); !slices.Equal(d.LockedTabs, []string{"Shell"}) {
		t.Fatal(d.LockedTabs)
	}
}

func TestItemEditsAndShortcuts(t *testing.T) {
	a, _, _ := newTestApp()
	copyIn(a, "first", "second")
	v := a.View(HistoryTab, "", 10, 0)
	second, first := v.Rows[0].ID, v.Rows[1].ID
	if err := a.SetItemText(second, "  "); err == nil {
		t.Fatal("empty text")
	}
	a.SetItemText(second, " edited ")
	a.SetItemDescription(second, " a note ")
	a.SetItemReferenceURL(second, "https://example.com ")
	a.ToggleItemMonospace(second)
	d, _ := a.ItemDetails(second)
	if d.Text != "edited" || d.Description != "a note" || d.ReferenceURL != "https://example.com" || d.Monospace != false {
		t.Fatalf("%+v", d) // Terminal items start monospaced: toggled off
	}
	if a.View(HistoryTab, "note", 1, 0).Total != 1 {
		t.Fatal("description not searchable")
	}
	sc := settings.Shortcut{KeyCode: 0, Modifiers: settings.Command | settings.Option}
	if err := a.SetItemShortcut(second, &sc); err != nil {
		t.Fatal(err)
	}
	if err := a.SetItemShortcut(first, &sc); err == nil || !strings.Contains(err.Error(), "edited") {
		t.Fatal(err)
	}
	for _, bad := range []settings.Shortcut{{KeyCode: 0}, {KeyCode: 56, Modifiers: settings.Shift}, a.GetSettings().GlobalAltPasteHotKey, a.GetSettings().GlobalHotKey} {
		if err := a.SetItemShortcut(first, &bad); err == nil {
			t.Errorf("%+v taken", bad)
		}
	}
	a.SetItemShortcut(second, nil)
	if d, _ := a.ItemDetails(second); d.Shortcut != nil {
		t.Fatal("not removed")
	}
}

func TestHotKeys(t *testing.T) {
	a, _, _ := newTestApp()
	hk := a.hotKeys.reg.(*FakeHotKeys)
	sys := a.System.(*FakeSystem)
	pb := a.Capture.Pasteboard.(*FakePasteboard)
	a.RegisterHotKeys()
	s := a.GetSettings()
	if r := hk.Registered(); r[hotKeyOpen] != s.GlobalHotKey || r[hotKeyQuick] != s.QuickPasteHotKey || r[hotKeyAltPaste] != s.GlobalAltPasteHotKey || len(r) != 3 {
		t.Fatal(r)
	}
	copyIn(a, "oldest", "previous", "newest")
	ids := map[string]string{}
	for _, r := range a.View(HistoryTab, "", 10, 0).Rows {
		ids[r.Text] = r.ID
	}
	sc := settings.Shortcut{KeyCode: 0, Modifiers: settings.Command | settings.Option}
	if err := a.SetItemShortcut(ids["oldest"], &sc); err != nil {
		t.Fatal(err)
	}
	if r := hk.Registered(); r[itemHotKeysBase] != sc {
		t.Fatal(r)
	}
	// recording: none registered; after it, all again
	a.SetRecording("picker", true)
	if len(hk.Registered()) != 0 {
		t.Fatal("registered while recording")
	}
	a.SetRecording("picker", false)
	if len(hk.Registered()) != 4 {
		t.Fatal(hk.Registered())
	}

	// quick paste: the one before the newest, in the default format (rich), moved to the top
	a.HotKey(hotKeyQuick)
	if c := pb.Contents(); c.Text != "previous" || c.RTF == nil {
		t.Fatalf("%+v", c)
	}
	time.Sleep(globalPasteDelay + 50*time.Millisecond)
	if sys.PasteCount() != 1 || a.View(HistoryTab, "", 1, 0).Rows[0].Text != "previous" {
		t.Fatal("quick paste")
	}
	// the global alternate paste: the newest, plain (the default is rich); ⌘V once V is released
	a.HotKey(hotKeyAltPaste)
	if c := pb.Contents(); c.Text != "previous" || c.RTF != nil {
		t.Fatalf("%+v", c)
	}
	time.Sleep(globalPasteDelay + 50*time.Millisecond)
	if sys.PasteCount() != 2 || !slices.Contains(sys.Waited, settings.KeyV) || !slices.Contains(sys.Waited, settings.KeyP) {
		t.Fatal(sys.PasteCount(), sys.Waited)
	}
	// an item's shortcut: that item, default format (v1 always pasted rich)
	s.RichTextPasteDefault = false
	a.SetSettings(s)
	a.HotKey(itemHotKeysBase)
	if c := pb.Contents(); c.Text != "oldest" || c.RTF != nil {
		t.Fatalf("%+v", c)
	}
	// deleting the item takes its hotkey away
	a.Delete(ids["oldest"])
	deadline := time.Now().Add(time.Second)
	for len(hk.Registered()) != 3 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(hk.Registered()) != 3 {
		t.Fatal(hk.Registered())
	}
	// a changed open shortcut registers again
	s.GlobalHotKey = settings.Shortcut{KeyCode: 49, Modifiers: settings.Option}
	a.SetSettings(s)
	if hk.Registered()[hotKeyOpen].KeyCode != 49 {
		t.Fatal(hk.Registered())
	}
}

func TestQuickPasteSkipsSeparators(t *testing.T) {
	a, _, _ := newTestApp()
	pb := a.Capture.Pasteboard.(*FakePasteboard)
	copyIn(a, "previous", "newest")
	a.History.InsertSeparator(a.View(HistoryTab, "", 1, 0).Rows[0].ID, "Favorites") // the newest item now
	a.HotKey(hotKeyQuick)
	if c := pb.Contents(); c.Text != "previous" {
		t.Fatalf("%+v", c)
	}
}

func TestOtherAppClosesPanel(t *testing.T) {
	a, win, _ := newTestApp()
	a.Panel.Show()
	a.Panel.OtherAppActivated()
	if a.Panel.State().Open || win.calls[len(win.calls)-1] != "hide" {
		t.Fatal(win.calls)
	}
	// the update overlay keeps it open
	a.Panel.Show()
	a.KeepPanelOpen("update", true)
	a.Panel.OtherAppActivated()
	if !a.Panel.State().Open {
		t.Fatal("closed with the update overlay")
	}
}

// ⌘Tab to Clipiary or a click on its Dock icon opens the panel, and never closes or resets an open one.
func TestActivatedOpensPanelOnce(t *testing.T) {
	a, win, _ := newTestApp()
	a.Panel.Activated()
	a.Panel.Activated()
	if st := a.Panel.State(); !st.Open || st.Opened != 1 || !slices.Equal(win.calls, []string{"show 376x600"}) {
		t.Fatalf("%+v %v", st, win.calls)
	}
	a.Panel.Hide()
	a.Panel.Activated()
	if st := a.Panel.State(); !st.Open || st.Opened != 2 {
		t.Fatalf("%+v", st)
	}
}

func TestNoHotKeysBesideAnotherClipiary(t *testing.T) {
	a, _, _ := newTestApp()
	hk := a.hotKeys.reg.(*FakeHotKeys)
	sys := a.System.(*FakeSystem)
	// a newer one beside: this one keeps its hotkeys (the newer gives way)
	sys.Others = 1
	a.RegisterHotKeys()
	if len(hk.Registered()) != 3 || !a.Permissions().OtherInstance || a.Permissions().HotKeysYielded {
		t.Fatal(hk.Registered())
	}
	// an older one: this one gives way
	sys.Older = 1
	a.RegisterHotKeys()
	if len(hk.Registered()) != 0 || !a.Permissions().HotKeysYielded {
		t.Fatal(hk.Registered())
	}
	sys.Others, sys.Older = 0, 0
	a.RegisterHotKeys()
	if len(hk.Registered()) != 3 {
		t.Fatal(hk.Registered())
	}
}
