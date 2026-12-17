package main

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestProgressInterruptOnlyOnKeyPress(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	m := &progressModel{ctx: ctx, interactive: true, interrupt: cancel}
	key := tea.Key{Code: 'c', Mod: tea.ModCtrl}
	m.Update(tea.KeyPressMsg(key))
	if ctx.Err() == nil || m.forceExit {
		t.Fatal("first Ctrl+C should request cancellation")
	}
	m.Update(tea.KeyReleaseMsg(key))
	if m.forceExit {
		t.Fatal("releasing Ctrl+C forced an exit")
	}
	_, cmd := m.Update(tea.KeyPressMsg(key))
	if !m.forceExit || cmd == nil {
		t.Fatal("second Ctrl+C should exit")
	}
}
