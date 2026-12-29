package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const favoriteFileName = "favorite-files.json"

func readFavorites(file string) ([]string, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := json.Unmarshal(data, &paths); err != nil {
		return nil, err
	}
	return cleanFilePaths(paths, 0), nil
}

func favoriteIndex(files []string, path string) int {
	path = filepath.Clean(path)
	return slices.IndexFunc(files, func(f string) bool { return strings.EqualFold(f, path) })
}

// Apply the state requested in the UI to the latest file, even if another
// instance has pinned the same document since the list was displayed.
func (p *recentPanel) setFavorite(file, path string, pinned bool) error {
	if !filepath.IsAbs(path) || strings.ContainsRune(path, 0) {
		return os.ErrInvalid
	}
	files, err := withFileListLock(file, func() ([]string, error) {
		current, err := readFavorites(file)
		if err != nil {
			return nil, err
		}
		index := favoriteIndex(current, path)
		if (index >= 0) == pinned {
			return current, nil
		}
		if pinned {
			current = append(current, filepath.Clean(path))
		} else {
			current = slices.Delete(current, index, index+1)
		}
		return current, saveLocalJSON(file, current)
	})
	if err == nil {
		p.favorites = files
	}
	return err
}

func (a *app) favoriteCaption(path string) string {
	if favoriteIndex(a.recent.favorites, path) >= 0 {
		return a.uiText(uiFavoriteUnpin)
	}
	return a.uiText(uiFavoritePin)
}

func (a *app) favoriteIcon(path string) string {
	if favoriteIndex(a.recent.favorites, path) >= 0 {
		return "i-favorite_pinned"
	}
	return "i-favorite_pin"
}

func (a *app) drawFavoritePin(dc uintptr, bounds rect, path string, ink, background paletteColor) {
	size := a.scale(17)
	drawUIIcon(dc, a.favoriteIcon(path), (int(bounds.left+bounds.right)-size)/2,
		(int(bounds.top+bounds.bottom)-size)/2, size, ink, background)
}

func (a *app) toggleFavorite(path string) {
	if a.busy || path == "" {
		return
	}
	file, err := localAppFile(favoriteFileName)
	if err != nil || a.recent.setFavorite(file, path, favoriteIndex(a.recent.favorites, path) < 0) != nil {
		a.reportStatus(a.uiText(uiFavoriteFailed))
		return
	}
	a.clearRecentPathTooltip()
	invalidate(a.recent.list)
	if a.home.visible { a.layoutHome() }
	for _, tab := range a.tabs {
		a.updateFavoriteButton(tab)
		invalidate(tab.pin)
	}
}

func (a *app) updateFavoriteButton(tab *documentTab) {
	path := a.contentOf(tab).path
	label := a.favoriteCaption(path)
	if getText(tab.pin) != label {
		setText(tab.pin, label)
	}
	a.setTooltip(tab.pin, label+" · "+filepath.Base(path))
}
