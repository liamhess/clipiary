package app

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/favorites"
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
	a := Build(Options{Window: win, Emit: ev, Pasteboard: &FakePasteboard{}, Frontmost: func() (string, string) { return "com.apple.Terminal", "Terminal" }})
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
	skip := map[string]bool{"Quit": false, "StartUpdater": true}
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
	return slices.Contains([]string{"CheckUpdate", "InstallUpdate", "OpenURL", "Copy"}, name)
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
	v := a.View(HistoryTab, "kube", 1)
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
	if a.View(HistoryTab, "", 10).Total != 0 {
		t.Fatal("not cleared")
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
