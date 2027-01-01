package guiapp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetupCompleted(t *testing.T) {
	home := t.TempDir()

	if setupCompleted(home) {
		t.Fatal("missing marker must not count as completed first-run")
	}

	if err := writeSetupMarker(home, "launched"); err != nil {
		t.Fatalf("write launched marker: %v", err)
	}
	if setupCompleted(home) {
		t.Fatal("launcher's launched marker must still show the first-run page")
	}

	if err := writeSetupMarker(home, "completed"); err != nil {
		t.Fatalf("write completed marker: %v", err)
	}
	if !setupCompleted(home) {
		t.Fatal("completed marker must open the version switcher")
	}
}

func TestSetupCompletedWhitespace(t *testing.T) {
	home := t.TempDir()
	path := setupMarkerPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create marker dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("completed\n"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if !setupCompleted(home) {
		t.Fatal("trailing newline in completed marker must be accepted")
	}
}
