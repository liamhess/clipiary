package app

import (
	"errors"
	"fmt"
)

// LoginItem is whether macOS starts Clipiary at login. macOS keeps it, not
// settings.json: the user can also change it in System Settings.
type LoginItem struct {
	On bool `json:"on"`
	// Denied: turned off in System Settings, where only the user can turn it on again.
	Denied bool `json:"denied,omitempty"`
}

// LoginItem reports it as it is now.
func (a *App) LoginItem() LoginItem {
	if a.System == nil {
		return LoginItem{}
	}
	on, denied := a.System.LoginItem()
	return LoginItem{On: on, Denied: denied}
}

// SetLoginItem turns launching at login on or off, and returns what it is
// then. If it was turned off in System Settings, turning it on opens them.
func (a *App) SetLoginItem(on bool) (LoginItem, error) {
	if a.System == nil {
		return LoginItem{}, errors.New("no login items here")
	}
	before := a.LoginItem()
	if on == before.On && (on || !before.Denied) {
		return before, nil // macOS takes adding it twice, or removing what isn't there, as an error
	}
	err := a.System.SetLoginItem(on)
	now := a.LoginItem()
	if on && now.Denied {
		a.System.OpenLoginItems()
		return now, nil
	}
	if err != nil {
		return now, fmt.Errorf("launch at login: %w", err)
	}
	return now, nil
}
