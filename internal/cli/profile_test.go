package cli

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestProfiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "profiles", "personal.env"), "")
	writeFile(t, filepath.Join(dir, "profiles", "personal.token-cmd"), "echo t-{repo}\n")
	writeFile(t, filepath.Join(dir, "profiles", "example-corp.env"), "")
	writeFile(t, filepath.Join(dir, "profiles", "example-corp.token-cmd"), "echo t\n")
	writeFile(t, filepath.Join(dir, "profiles", "example-corp.mcp"), "example-corp-mcp\n")
	writeFile(t, filepath.Join(dir, "kits", "example-corp", "example-corp.yaml"), "")
	writeFile(t, filepath.Join(dir, "profiles", "Bad-Name.env"), "")

	names, err := listProfiles(dir)
	if err != nil || !slices.Equal(names, []string{"example-corp", "personal"}) {
		t.Fatalf("listProfiles = %v, %v", names, err)
	}

	assets := filepath.Join(dir, "assets")
	p, err := loadProfile(dir, assets, "personal")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kit != filepath.Join(assets, "kits", "default") || p.MCP != "none" || p.TokenCmd != "echo t-{repo}" {
		t.Errorf("personal: %+v", p)
	}
	p, err = loadProfile(dir, assets, "example-corp")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kit != filepath.Join(dir, "kits", "example-corp") || p.MCP != "example-corp-mcp" {
		t.Errorf("example-corp: %+v", p)
	}
	if _, err := loadProfile(dir, assets, "missing"); err == nil {
		t.Error("missing: want error")
	}
}

func TestValidName(t *testing.T) {
	for n, want := range map[string]bool{"example-corp-claude-r": true, "": false, "../x": false, "a/b": false, ".x": false} {
		if got := validName(n); got != want {
			t.Errorf("validName(%q) = %v", n, got)
		}
	}
}
