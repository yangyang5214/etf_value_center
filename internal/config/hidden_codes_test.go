package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadHiddenIndexCodes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hidden.txt")
	body := "# comment\n\nSZ399393\nSZ399006\n# tail\nSZ399393\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	codes, err := LoadHiddenIndexCodes(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 2 || codes[0] != "SZ399393" || codes[1] != "SZ399006" {
		t.Fatalf("got %#v", codes)
	}
	missing, err := LoadHiddenIndexCodes(filepath.Join(dir, "nope.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if missing != nil {
		t.Fatalf("expected nil slice, got %#v", missing)
	}
}

