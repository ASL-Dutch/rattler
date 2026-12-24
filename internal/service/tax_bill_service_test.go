package service

import (
	"os"
	"path/filepath"
	"testing"

	"sysafari.com/softpak/rattler/internal/config"
)

func TestFindTaxBillFileBackupOnlyOriginalName(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "original")
	backup := filepath.Join(root, "backup")
	if err := os.MkdirAll(original, 0o755); err != nil {
		t.Fatal(err)
	}
	dated := filepath.Join(backup, "2026", "05")
	if err := os.MkdirAll(dated, 0o755); err != nil {
		t.Fatal(err)
	}
	backed := filepath.Join(dated, "202605_DI-18-AI-2026-00441622.pdf")
	if err := os.WriteFile(backed, []byte("%PDF-1.4 test"), 0o644); err != nil {
		t.Fatal(err)
	}

	config.GlobalConfig = &config.AppConfig{
		Storage: config.ServiceDirs{
			NL: config.CountryDirs{
				TaxBillOriginal: original,
				TaxBillBackup:   backup,
			},
		},
	}

	got, err := NewTaxBillService().FindTaxBillFile("DI-18-AI-2026-00441622.pdf", "NL")
	if err != nil {
		t.Fatalf("FindTaxBillFile: %v", err)
	}
	if got != backed {
		t.Fatalf("got %s want %s", got, backed)
	}
}

func TestFindTaxBillFileOriginalPreferredWhenBothExist(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "original")
	backup := filepath.Join(root, "backup", "2026", "05")
	if err := os.MkdirAll(original, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backup, 0o755); err != nil {
		t.Fatal(err)
	}
	origFile := filepath.Join(original, "DI-18-AI-2026-00441622.pdf")
	backFile := filepath.Join(backup, "202605_DI-18-AI-2026-00441622.pdf")
	if err := os.WriteFile(origFile, []byte("orig"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backFile, []byte("back"), 0o644); err != nil {
		t.Fatal(err)
	}

	config.GlobalConfig = &config.AppConfig{
		Storage: config.ServiceDirs{
			NL: config.CountryDirs{
				TaxBillOriginal: original,
				TaxBillBackup:   filepath.Join(root, "backup"),
			},
		},
	}

	got, err := NewTaxBillService().FindTaxBillFile("DI-18-AI-2026-00441622.pdf", "NL")
	if err != nil {
		t.Fatalf("FindTaxBillFile: %v", err)
	}
	if got != origFile {
		t.Fatalf("got %s want original %s", got, origFile)
	}
}
