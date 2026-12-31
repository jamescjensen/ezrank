package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunPreservesTrailingCarriageReturn(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.txt")
	ranked := filepath.Join(dir, "ranked.txt")
	updated := filepath.Join(dir, "updated.txt")
	if err := os.WriteFile(input, []byte("item\r"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(input, "", ranked); err != nil {
		t.Fatal(err)
	}
	if err := run(input, ranked, updated); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(updated)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "item\r\r\n"; got != want {
		t.Errorf("updated ranking = %q, want %q", got, want)
	}
}

func TestWriteRankingPreservesDestinationPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ranked.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeRanking(path, []string{"new"}, "\n"); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := after.Mode().Perm(), before.Mode().Perm(); got != want {
		t.Errorf("destination permissions = %04o, want %04o", got, want)
	}
}
