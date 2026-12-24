package archive

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRunOnceArchivesOverdueAndKeepsActive(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	archiveRoot := filepath.Join(root, "archive")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(srcDir, "old.pdf")
	newFile := filepath.Join(srcDir, "new.pdf")
	if err := os.WriteFile(oldFile, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newFile, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Date(2023, 5, 2, 8, 0, 0, 0, time.Local)
	newTime := time.Date(2025, 5, 2, 8, 0, 0, 0, time.Local)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newFile, newTime, newTime); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 24, 6, 0, 0, 0, time.Local)
	opts := Options{
		RootDir:     archiveRoot,
		ActiveYears: 3,
		WindowStart: "05:00",
		WindowEnd:   "09:00",
		Sources:     []Source{{ID: "tax-bill-nl", Dirs: []string{srcDir}}},
		Now:         func() time.Time { return now },
	}
	if err := RunOnce(opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatal("overdue file should be moved away")
	}
	if _, err := os.Stat(newFile); err != nil {
		t.Fatal("active file should stay")
	}
	zipPath := filepath.Join(archiveRoot, "tax-bill-nl", "2023", "2023-05.zip")
	if err := VerifyZipContains(zipPath, []string{"old.pdf"}); err != nil {
		t.Fatal(err)
	}
}

func TestRunOnceOutsideWindowDoesNothing(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(srcDir, "old.pdf")
	if err := os.WriteFile(oldFile, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Date(2023, 5, 2, 8, 0, 0, 0, time.Local)
	_ = os.Chtimes(oldFile, oldTime, oldTime)

	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	opts := Options{
		RootDir:     filepath.Join(root, "archive"),
		ActiveYears: 3,
		WindowStart: "05:00",
		WindowEnd:   "09:00",
		Sources:     []Source{{ID: "tax-bill-nl", Dirs: []string{srcDir}}},
		Now:         func() time.Time { return now },
	}
	if err := RunOnce(opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldFile); err != nil {
		t.Fatal("outside window must not move files")
	}
}

func TestRunOnceDedupKeepsOneCopyInZip(t *testing.T) {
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
	_ = os.WriteFile(orig, []byte("o"), 0o644)
	_ = os.WriteFile(back, []byte("b"), 0o644)
	early := time.Date(2023, 5, 2, 8, 0, 0, 0, time.Local)
	late := time.Date(2025, 6, 1, 8, 0, 0, 0, time.Local)
	_ = os.Chtimes(orig, early, early)
	_ = os.Chtimes(back, late, late)

	now := time.Date(2026, 12, 24, 6, 0, 0, 0, time.Local)
	archiveRoot := filepath.Join(root, "archive")
	opts := Options{
		RootDir:     archiveRoot,
		ActiveYears: 3,
		WindowStart: "05:00",
		WindowEnd:   "09:00",
		Sources: []Source{{
			ID:         "tax-bill-nl",
			Dirs:       []string{original, filepath.Join(root, "backup")},
			BackupRoot: filepath.Join(root, "backup"),
		}},
		Now: func() time.Time { return now },
	}
	if err := RunOnce(opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(orig); !os.IsNotExist(err) {
		t.Fatal("original copy should be gone")
	}
	if _, err := os.Stat(back); !os.IsNotExist(err) {
		t.Fatal("backup copy should be gone")
	}
	zipPath := filepath.Join(archiveRoot, "tax-bill-nl", "2023", "2023-05.zip")
	if err := VerifyZipContains(zipPath, []string{"202305_bill.pdf"}); err != nil {
		t.Fatal(err)
	}
}
