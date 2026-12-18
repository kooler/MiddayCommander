package app

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCtrlRShowsAFileAddedOutsideAndKeepsTheCursor(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	for _, n := range []string{"b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m := newModel(t)
	m.activePanel().SetPath(dir)
	m = runAll(t, m, m.activePanel().LoadDir())
	m.activePanel().RestoreCursor("c.txt")

	// Another program adds a file that sorts above the cursor.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	m, cmd := run(t, m, tea.KeyMsg{Type: tea.KeyCtrlR})
	m = runAll(t, m, cmd)

	if got := m.activePanel().CurrentEntry().Name(); got != "c.txt" {
		t.Errorf("cursor on %q after refresh, want c.txt", got)
	}
	m.activePanel().RestoreCursor("a.txt")
	if got := m.activePanel().CurrentEntry().Name(); got != "a.txt" {
		t.Error("new file not shown after Ctrl+R")
	}
}

func TestCtrlEOpensRunCommand(t *testing.T) {
	isolate(t)
	m := newModel(t)
	m, _ = run(t, m, tea.KeyMsg{Type: tea.KeyCtrlE})
	if m.cmdExec == nil {
		t.Fatal("Ctrl+E did not open the run command box")
	}
}
