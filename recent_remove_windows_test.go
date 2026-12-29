package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecentRemove(t *testing.T) {
	dir := t.TempDir()
	history := filepath.Join(dir, "recent-files.json")
	var paths []string
	for i := 0; i < recentFilePreview+2; i++ {
		paths = append(paths, filepath.Join(dir, fmt.Sprint(i), "same.pdf"))
	}
	if err := os.MkdirAll(filepath.Dir(paths[2]), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths[2], []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := saveLocalJSON(history, paths); err != nil {
		t.Fatal(err)
	}
	p := recentPanel{files: slices.Clone(paths)}
	check := func(want []string, visible int) {
		t.Helper()
		if !slices.Equal(p.files, want) || !slices.Equal(readRecentFiles(history), want) || p.visibleCount() != visible {
			t.Fatalf("panel %v, disk %v, visible %d, want %v (%d)", p.files, readRecentFiles(history), p.visibleCount(), want, visible)
		}
	}
	remove := func(path string) {
		t.Helper()
		if err := p.removePath(history, path); err != nil {
			t.Fatal(err)
		}
	}
	// A second instance updates the history after the panel has loaded.
	newest := filepath.Join(dir, "new.pdf")
	if _, err := storeRecentFile(history, newest); err != nil {
		t.Fatal(err)
	}
	remove(paths[2])
	want := append([]string{newest}, slices.Delete(slices.Clone(paths), 2, 3)...)
	check(want, recentFilePreview)
	if data, err := os.ReadFile(paths[2]); err != nil || string(data) != "unchanged" {
		t.Fatal("document changed", err)
	}
	p.expanded = true
	remove(want[len(want)-1])
	want = want[:len(want)-1]
	check(want, len(want))
	remove(newest)
	want = want[1:]
	check(want, recentFilePreview)
	if p.expanded {
		t.Fatal("expected compact panel")
	}
	for len(want) > 0 {
		remove(want[0])
		want = want[1:]
		check(want, len(want))
	}
}

func TestRecentRemoveWriteFailure(t *testing.T) {
	dir := t.TempDir()
	history := filepath.Join(dir, "recent-files.json")
	path := filepath.Join(dir, "keep.pdf")
	p := recentPanel{files: []string{path}}
	if err := saveLocalJSON(history, p.files); err != nil {
		t.Fatal(err)
	}
	// Windows denies replacement of a read-only destination.
	if err := os.Chmod(history, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(history, 0600)
	if p.removePath(history, path) == nil || !slices.Equal(p.files, []string{path}) || !slices.Equal(readRecentFiles(history), p.files) {
		t.Fatal("failed write must preserve the panel and history")
	}
}
