package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFavoritesIndependentOfHistory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, favoriteFileName)
	history := filepath.Join(dir, "recent-files.json")
	first := filepath.Join(dir, "one", "Ceník.pdf")
	second := filepath.Join(dir, "two", "Ceník.pdf")
	p := recentPanel{files: []string{first, second}}
	if err := saveLocalJSON(history, p.files); err != nil {
		t.Fatal(err)
	}
	set := func(panel *recentPanel, path string, pin bool) {
		t.Helper()
		if err := panel.setFavorite(file, path, pin); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want ...string) {
		t.Helper()
		reloaded, err := readFavorites(file)
		if err != nil || !slices.Equal(reloaded, want) || !slices.Equal(p.favorites, want) {
			t.Fatalf("disk %v, panel %v, want %v, error %v", reloaded, p.favorites, want, err)
		}
	}
	set(&p, first, true)
	set(&recentPanel{}, second, true)
	set(&p, strings.ToUpper(first), true)
	check(first, second)
	if !slices.Equal(readRecentFiles(history), []string{first, second}) {
		t.Fatal("pinning changed history")
	}
	if err := p.applyRemoval(history, first, recentRemoveOne); err != nil {
		t.Fatal(err)
	}
	check(first, second)
	if err := p.applyRemoval(history, "", recentClearAll); err != nil {
		t.Fatal(err)
	}
	check(first, second)
	set(&p, first, false)
	check(second)
	set(&p, second, false)
	check()
	if len(readRecentFiles(history)) != 0 {
		t.Fatal("unpin restored history")
	}
}

func TestFavoritesPreserveOnError(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, favoriteFileName)
	path := filepath.Join(dir, "keep.pdf")
	p := recentPanel{}
	if err := p.setFavorite(file, path, true); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(file, 0600)
	if p.setFavorite(file, path, false) == nil || !slices.Equal(p.favorites, []string{path}) {
		t.Fatal("failed write changed pin state")
	}
	if err := os.Chmod(file, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("["), 0600); err != nil {
		t.Fatal(err)
	}
	if p.setFavorite(file, path, false) == nil {
		t.Fatal("overwrote unreadable favorites")
	}
}

func TestFavoritesUncappedAndDistinctIcons(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, favoriteFileName)
	var paths []string
	for i := 0; i <= recentFileLimit; i++ {
		paths = append(paths, filepath.Join(dir, fmt.Sprintf("%d.pdf", i)))
	}
	if err := saveLocalJSON(file, paths); err != nil {
		t.Fatal(err)
	}
	if got, err := readFavorites(file); err != nil || !slices.Equal(got, paths) {
		t.Fatal("favorites truncated", err)
	}
	for _, size := range []int{14, 17, 26, 34} {
		pin, pinned := uiIcons.mask("i-favorite_pin", size), uiIcons.mask("i-favorite_pinned", size)
		if len(pin) != size*size || len(pinned) != size*size || slices.Equal(pin, pinned) {
			t.Fatal("missing or identical pins", size)
		}
	}
}
