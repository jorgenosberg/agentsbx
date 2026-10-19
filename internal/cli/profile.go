package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

// profile is what a profile name resolves to under Dir().
type profile struct {
	Env      string // env file passed to sbx create
	TokenCmd string // host command that prints a GitHub token, {repo} not yet replaced
	Kit      string // profile kit directory
	MCP      string // the one server in the sandbox's static MCP set
}

// listProfiles returns the profile names that have an env file, sorted.
func listProfiles(dir string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "profiles", "*.env"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, m := range matches {
		if n := strings.TrimSuffix(filepath.Base(m), ".env"); sandbox.ValidProfile(n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names, nil
}

// loadProfile resolves name, falling back to the built-in default kit under
// assets and to the "none" MCP server.
func loadProfile(dir, assets, name string) (profile, error) {
	base := filepath.Join(dir, "profiles", name)
	p := profile{
		Env: base + ".env",
		Kit: filepath.Join(dir, "kits", name),
		MCP: "none",
	}
	if _, err := os.Stat(p.Env); err != nil {
		return p, fmt.Errorf("unknown profile %q: %w", name, err)
	}
	raw, err := os.ReadFile(base + ".token-cmd")
	if err != nil {
		return p, fmt.Errorf("profile %q: %w", name, err)
	}
	p.TokenCmd = strings.TrimSpace(string(raw))
	if _, err := os.Stat(p.Kit); errors.Is(err, os.ErrNotExist) {
		p.Kit = filepath.Join(assets, "kits", "default")
	} else if err != nil {
		return p, err
	}
	raw, err = os.ReadFile(base + ".mcp")
	if err == nil {
		if s := strings.TrimSpace(string(raw)); s != "" {
			p.MCP = s
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return p, err
	}
	return p, nil
}
