package service

import (
	"os"
	"path/filepath"
	"testing"

	"sysafari.com/softpak/rattler/internal/config"
)

func TestSearchTaxBillScansOriginalAndBackupAndDedups(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "original")
	backup := filepath.Join(root, "backup", "2026", "05")
	if err := os.MkdirAll(original, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backup, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(original, "JOB123.pdf"), []byte("o"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backup, "202605_JOB123.pdf"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(original, "ONLYORIG_JOB123.pdf"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	config.GlobalConfig = &config.AppConfig{
		Storage: config.ServiceDirs{
			NL: config.CountryDirs{
				TaxBillOriginal: original,
				TaxBillBackup:   filepath.Join(root, "backup"),
			},
		},
		Watchers: config.WatchersConfig{
			Export: config.ExportWatchConfig{
				NL: config.CountryWatchConfig{BackupDir: filepath.Join(root, "export")},
			},
		},
	}

	sf := &SearchFile{
		DeclareCountry: "NL",
		Type:           "TAX_BILL",
		Filenames:      []string{"JOB123"},
	}
	got, errs := sf.GetSearchResult()
	if len(errs) > 0 {
		t.Fatalf("errs=%v", errs)
	}
	if len(got) != 2 {
		t.Fatalf("got %d results want 2: %+v", len(got), got)
	}
}

func TestSearchTaxBillWhenBackupMissing(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "original")
	if err := os.MkdirAll(original, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(original, "JOB999.pdf"), []byte("o"), 0o644); err != nil {
		t.Fatal(err)
	}
	config.GlobalConfig = &config.AppConfig{
		Storage: config.ServiceDirs{
			NL: config.CountryDirs{
				TaxBillOriginal: original,
				TaxBillBackup:   filepath.Join(root, "missing-backup"),
			},
		},
	}
	sf := &SearchFile{DeclareCountry: "NL", Type: "TAX_BILL", Filenames: []string{"JOB999"}}
	got, errs := sf.GetSearchResult()
	if len(errs) > 0 {
		t.Fatalf("errs=%v", errs)
	}
	if len(got) != 1 {
		t.Fatalf("got %d want 1", len(got))
	}
}
