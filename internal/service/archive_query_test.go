package service

import (
	"os"
	"path/filepath"
	"testing"

	"sysafari.com/softpak/rattler/internal/archive"
	"sysafari.com/softpak/rattler/internal/config"
)

func TestListAndFindArchiveZip(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "tax-bill-nl", "2023")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(root, "a.pdf")
	if err := os.WriteFile(payload, []byte("pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(src, "2023-05.zip")
	if err := archive.WriteOrAppendZip(zipPath, []archive.ZipEntry{{Name: "202305_JOB1.pdf", Path: payload}}); err != nil {
		t.Fatal(err)
	}
	config.GlobalConfig = &config.AppConfig{
		Archive: config.ArchiveConfig{RootDir: root},
	}

	list, err := ListArchiveZips("2023-01", "2023-12", "tax-bill-nl")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].FileCount != 1 {
		t.Fatalf("list=%+v", list)
	}
	_, dl, ok := FindArchivedFile("tax-bill-nl", "JOB1.pdf")
	if !ok {
		t.Fatal("expected archived file")
	}
	if dl != "/api/archives/tax-bill-nl/2023/05/download" {
		t.Fatalf("download path=%s", dl)
	}
}
