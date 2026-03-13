package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	randomSource = rand.New(rand.NewSource(time.Now().UnixNano()))
	randomMu     sync.Mutex

	backgroundIndexMu sync.RWMutex
	backgroundIndex   map[string]string
	backgroundPaths   []string
	backgroundImages  = map[string]image.Image{}
)

func randomIndex(limit int) int {
	randomMu.Lock()
	defer randomMu.Unlock()
	return randomSource.Intn(limit)
}

func listBackgrounds(backgroundDir string) ([]string, map[string]string, error) {
	backgroundIndexMu.RLock()
	if len(backgroundPaths) > 0 && backgroundIndex != nil {
		paths := append([]string(nil), backgroundPaths...)
		index := make(map[string]string, len(backgroundIndex))
		for key, value := range backgroundIndex {
			index[key] = value
		}
		backgroundIndexMu.RUnlock()
		return paths, index, nil
	}
	backgroundIndexMu.RUnlock()

	entries, err := os.ReadDir(backgroundDir)
	if err != nil {
		return nil, nil, fmt.Errorf("read background directory: %w", err)
	}

	paths := make([]string, 0, len(entries))
	index := make(map[string]string, len(entries)*4)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			continue
		}

		fullPath := filepath.Join(backgroundDir, entry.Name())
		paths = append(paths, fullPath)

		name := entry.Name()
		base := strings.TrimSuffix(name, filepath.Ext(name))
		index[name] = fullPath
		index[base] = fullPath
		index[fullPath] = fullPath
		if strings.HasPrefix(base, "background-") {
			trimmed := strings.TrimPrefix(base, "background-")
			if trimmed != "" {
				index[trimmed] = fullPath
			}
		}
	}

	if len(paths) == 0 {
		return nil, nil, fmt.Errorf("no background images found in %s", backgroundDir)
	}

	sort.Strings(paths)

	backgroundIndexMu.Lock()
	backgroundPaths = append([]string(nil), paths...)
	backgroundIndex = make(map[string]string, len(index))
	for key, value := range index {
		backgroundIndex[key] = value
	}
	backgroundIndexMu.Unlock()

	return paths, index, nil
}

func chooseRandomBackground(backgroundDir string) (string, error) {
	paths, _, err := listBackgrounds(backgroundDir)
	if err != nil {
		return "", err
	}

	return paths[randomIndex(len(paths))], nil
}

func resolveBackgroundPath(backgroundDir string, requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" {
		return chooseRandomBackground(backgroundDir)
	}

	_, index, err := listBackgrounds(backgroundDir)
	if err != nil {
		return "", err
	}

	if path, ok := index[requested]; ok {
		return path, nil
	}

	base := requested
	if ext := strings.ToLower(filepath.Ext(base)); ext != "" {
		base = strings.TrimSuffix(base, filepath.Ext(base))
	}
	if path, ok := index[base]; ok {
		return path, nil
	}
	if !strings.HasPrefix(base, "background-") {
		if path, ok := index["background-"+base]; ok {
			return path, nil
		}
	}

	return "", fmt.Errorf("background %q not found in %s", requested, backgroundDir)
}

func loadBackgroundImage(path string) (image.Image, error) {
	backgroundIndexMu.RLock()
	cached := backgroundImages[path]
	backgroundIndexMu.RUnlock()
	if cached != nil {
		return cached, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open background image %s: %w", path, err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode background image %s: %w", path, err)
	}

	backgroundIndexMu.Lock()
	backgroundImages[path] = img
	backgroundIndexMu.Unlock()
	return img, nil
}