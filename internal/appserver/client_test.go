package appserver

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindCodexBinaryFallsBackToLocalBin(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(bin, "codex")
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("CODEX_BIN", "")
	t.Setenv("PATH", t.TempDir())
	got, err := findCodexBinary()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindCodexBinaryHonorsOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "codex-custom")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_BIN", path)
	got, err := findCodexBinary()
	if err != nil {
		t.Fatal(err)
	}
	if got != path {
		t.Fatalf("got %q, want %q", got, path)
	}
}
