// Package agentsbx embeds the sandbox kits and profile env files, which sbx needs as files on disk.
package agentsbx

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed kits profiles/*.env
var assets embed.FS

// Extract writes the embedded kits/ and profiles/*.env under dst, overwriting what is there.
func Extract(dst string) error {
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
