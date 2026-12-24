package archive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteMonthZipAndVerify(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "a.pdf")
	if err := os.WriteFile(src, []byte("pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(root, "2023", "2023-05.zip")
	if err := WriteOrAppendZip(zipPath, []ZipEntry{{Name: "a.pdf", Path: src}}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyZipContains(zipPath, []string{"a.pdf"}); err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 1 || r.File[0].Name != "a.pdf" {
		t.Fatalf("zip entries=%v", r.File)
	}
}

func TestAppendZipSkipsExistingName(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a.pdf")
	b := filepath.Join(root, "b.pdf")
	if err := os.WriteFile(a, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(root, "2023-05.zip")
	if err := WriteOrAppendZip(zipPath, []ZipEntry{{Name: "a.pdf", Path: a}}); err != nil {
		t.Fatal(err)
	}
	if err := WriteOrAppendZip(zipPath, []ZipEntry{{Name: "a.pdf", Path: a}, {Name: "b.pdf", Path: b}}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyZipContains(zipPath, []string{"a.pdf", "b.pdf"}); err != nil {
		t.Fatal(err)
	}
}
