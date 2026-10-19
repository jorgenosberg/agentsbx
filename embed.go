// Package agentsbx embeds the built-in sandbox kits, which sbx needs as files on disk.
package agentsbx

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed kits
var assets embed.FS

// Extract replaces dst with the embedded kits/, so kits dropped from a newer build don't linger.
func Extract(dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return fs.WalkDir(assets, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := assets.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
