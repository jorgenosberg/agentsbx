package agentsbx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	dst := t.TempDir()
	if err := Extract(dst); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"kits/repo/repo.yaml", "kits/example-corp/example-corp-context.md", "profiles/personal.env"} {
		if _, err := os.Stat(filepath.Join(dst, f)); err != nil {
			t.Error(err)
		}
	}
	if err := Extract(dst); err != nil {
		t.Fatalf("second extract: %v", err)
	}
}
