package engine

import (
	"os"
	"path/filepath"
	"testing"

	"saundo/internal/receivers"
	"saundo/internal/settings"
)

// A previous session seeds the selection once; clearing it must survive the next launch.
func TestPlayerRemembersSelectedGroup(t *testing.T) {
	dir := t.TempDir()
	if err := settings.NewStoreAt(filepath.Join(dir, "settings.json")).Update(func(s *settings.Settings) { s.LastTargets = []string{"office"} }); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "receivers.json")
	if err := os.WriteFile(path, []byte(`{"version":2,"entries":[{"key":"office","kind":"discovered","name":"Office"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	open := func() *PlayerInput {
		p, err := NewPlayerInput(dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := open()
	rows := p.Snapshot().Receivers
	if len(rows) != 1 || !rows[0].AutoConnect || rows[0].Online {
		t.Fatalf("remembered offline room missing: %v", rows)
	}
	p.Close()
	store := receivers.NewStoreAt(path)
	reg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg.Entries[0].AutoConnect = false
	if err = store.Save(reg); err != nil {
		t.Fatal(err)
	}
	p = open()
	defer p.Close()
	if len(receivers.AutoTargets(p.reg)) != 0 {
		t.Fatal("re-enabled forgotten room")
	}
}
