package main

import (
	"os"
	"path/filepath"
	"strings"
)

const defaultVault = "~/notes/obsedian"

func vaultDefault() string {
	if vault := strings.TrimSpace(os.Getenv("OBSCALIDRAW_VAULT")); vault != "" {
		return vault
	}
	return defaultVault
}

func resolvePath(vault, path string) (string, error) {
	vault, err := expandHome(vault)
	if err != nil {
		return "", err
	}
	path, err = expandHome(path)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	return filepath.Join(vault, path), nil
}

func expandHome(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			return home, nil
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

func slug(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
