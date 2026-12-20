package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.bin")
	if err := writeFileAtomic(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "hello" {
		t.Fatalf("stored %q %v", got, err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}

	if os.Geteuid() == 0 {
		t.Skip("root can write a 0555 directory")
	}
	ro := filepath.Join(dir, "ro")
	if err := os.Mkdir(ro, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(ro, 0o700) })
	dest := filepath.Join(ro, "x")
	if err := writeFileAtomic(dest, []byte("nope"), 0o600); err == nil {
		t.Fatal("expected a write error")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("failed write left a destination file")
	}
}
