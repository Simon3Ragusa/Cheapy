package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataHomeAfterRename(t *testing.T) {
	base := t.TempDir()
	current := filepath.Join(base, "Cheapy")
	if got := dataHome(base); got != current {
		t.Fatalf("new installation: got %q", got)
	}
	legacy := filepath.Join(base, "FinanceTracker")
	if err := os.Mkdir(legacy, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := dataHome(base); got != legacy {
		t.Fatalf("upgrade lost the existing data directory: got %q", got)
	}
	if err := os.Mkdir(current, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := dataHome(base); got != current {
		t.Fatalf("existing Cheapy installation: got %q", got)
	}
}
