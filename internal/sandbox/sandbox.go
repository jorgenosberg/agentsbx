// Package sandbox holds the naming and validation rules for agentsbx sandboxes.
package sandbox

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Workloads maps each agent to its pinned sbx kit image.
var Workloads = map[string]string{
	"claude": "docker.io/docker/sbx-kit-claude:2.1.278",
	"codex":  "docker.io/docker/sbx-kit-codex:0.157.0",
}

// MCPServers maps each profile to the server in its static MCP set.
var MCPServers = map[string]string{
	"example-corp":    "example-corp-mcp",
	"personal": "none",
}

// Profiles lists the known profile names, sorted.
func Profiles() []string {
	return slices.Sorted(maps.Keys(MCPServers))
}

var (
	repoRe   = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	branchRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._/-]*$`)
)

type Spec struct {
	Profile   string
	Agent     string
	Repo      string
	Workspace string
	Branch    string
}

// ErrUsage marks a profile or agent that isn't known.
var ErrUsage = fmt.Errorf("unknown profile or agent")

// Validate checks s in the same order the shell script did.
func (s Spec) Validate() error {
	if _, ok := Workloads[s.Agent]; !ok {
		return ErrUsage
	}
	if _, ok := MCPServers[s.Profile]; !ok {
		return ErrUsage
	}
	if !repoRe.MatchString(s.Repo) {
		return fmt.Errorf("repo must be owner/name")
	}
	if s.Branch != "" && !branchRe.MatchString(s.Branch) {
		return fmt.Errorf("invalid branch name: %s", s.Branch)
	}
	return nil
}

// RepoName is the part of Repo after the owner.
func (s Spec) RepoName() string {
	_, name, _ := strings.Cut(s.Repo, "/")
	return name
}

// Name is <profile>-<agent>-<repo>, plus -<workspace> when a workspace or branch is set.
func (s Spec) Name() (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	name := s.Profile + "-" + s.Agent + "-" + Slugify(s.RepoName())
	ws := s.Workspace
	if ws == "" {
		ws = s.Branch
	}
	if ws != "" {
		slug := Slugify(ws)
		if slug == "" {
			return "", fmt.Errorf("invalid workspace name: %s", ws)
		}
		name += "-" + slug
	}
	return name, nil
}

// Slugify lowercases ASCII letters and collapses every other run of bytes outside [a-z0-9] into one dash.
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if ('a' <= c && c <= 'z') || ('0' <= c && c <= '9') {
			b.WriteByte(c)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
