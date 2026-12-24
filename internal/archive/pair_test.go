package archive

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPairUsesEarlierMtimeAndKeepsBackupName(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "original")
	backup := filepath.Join(root, "backup", "2023", "05")
	if err := os.MkdirAll(original, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backup, 0o755); err != nil {
		t.Fatal(err)
	}
	orig := filepath.Join(original, "bill.pdf")
	back := filepath.Join(backup, "202305_bill.pdf")
	if err := os.WriteFile(orig, []byte("orig"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(back, []byte("back"), 0o644); err != nil {
		t.Fatal(err)
	}
	early := time.Date(2023, 5, 2, 10, 0, 0, 0, time.Local)
	late := time.Date(2025, 6, 1, 10, 0, 0, 0, time.Local)
	if err := os.Chtimes(orig, early, early); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(back, late, late); err != nil {
		t.Fatal(err)
	}

	groups, err := CollectLogicalFiles([]string{original, backup})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("groups=%d want 1", len(groups))
	}
	g := groups[0]
	if !g.AgeMtime.Equal(early) {
		t.Fatalf("age mtime=%v want %v", g.AgeMtime, early)
	}
	if filepath.Base(g.KeepPath) != "202305_bill.pdf" {
		t.Fatalf("keep %s want backup name", g.KeepPath)
	}
	if len(g.AllPaths) != 2 {
		t.Fatalf("all paths=%d want 2", len(g.AllPaths))
	}
}
