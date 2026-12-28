package app

import (
	"errors"
	"testing"
)

func TestLoginItem(t *testing.T) {
	a, _, _ := newTestApp()
	sys := a.System.(*FakeSystem)
	set := func(on bool, want LoginItem) {
		t.Helper()
		if got, err := a.SetLoginItem(on); err != nil || got != want || a.LoginItem() != want {
			t.Fatalf("SetLoginItem(%v) = %+v, %v; now %+v", on, got, err, a.LoginItem())
		}
	}
	set(true, LoginItem{On: true})
	set(false, LoginItem{})

	// turned off in System Settings: only they can turn it on again
	sys.Login, sys.LoginDenied = true, true
	set(true, LoginItem{Denied: true})
	if sys.LoginItemsOpened != 1 {
		t.Fatalf("Login Items opened %d times", sys.LoginItemsOpened)
	}
	set(false, LoginItem{}) // removes it

	// nothing to change: macOS isn't asked (it would fail)
	sys.LoginErr = errors.New("no")
	set(false, LoginItem{})
	if got, err := a.SetLoginItem(true); err == nil || got.On {
		t.Fatalf("%+v, %v", got, err)
	}
}
