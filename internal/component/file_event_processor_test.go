package component

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWaitForFileStable_growingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "growing.bin")

	if err := os.WriteFile(path, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		time.Sleep(300 * time.Millisecond)
		_ = os.WriteFile(path, []byte("hello world"), 0o644)
		close(done)
	}()

	ok, err := waitForFileStable(path, fileStabilityOptions{
		maxAttempts:           30,
		pollInterval:          100 * time.Millisecond,
		stabilityRequiredHits: 2,
		minSize:               10,
	})
	<-done

	if !ok {
		t.Fatalf("expected stable file, err=%v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() < 10 {
		t.Fatalf("unexpected size %d", info.Size())
	}
}

func TestWaitForFileStable_tooSmallNeverReady(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tiny.bin")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	ok, err := waitForFileStable(path, fileStabilityOptions{
		maxAttempts:           3,
		pollInterval:          50 * time.Millisecond,
		stabilityRequiredHits: 2,
		minSize:               100,
	})
	if ok {
		t.Fatal("expected not ready for undersized file")
	}
	if err == nil {
		t.Fatal("expected error")
	}
}
