// Package sandbox holds the naming and validation rules for agentsbx sandboxes.
package sandbox

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Workloads maps each agent to its sbx kit. The digest is what gets pulled,
// so a re-pushed tag can't change the kit; the tag is for readers.
var Workloads = map[string]string{
	"claude": "docker.io/docker/sbx-kit-claude:2.1.278@sha256:2260a38adfd98dc322a93b50dd15834a4c11a60361239fb05cdf94d54870a03f",
	"codex":  "docker.io/docker/sbx-kit-codex:0.157.0@sha256:fd681b13edd6639ca143f71c4f9a576ca166f1e87ef3e34d33e357ecdad90edc",
}

var (
	profileRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	repoRe    = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	branchRe  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._/-]*$`)
)

type Spec struct {
	Profile   string
	Agent     string
	Repo      string
	Workspace string
	Branch    string
}

// ErrUsage marks an agent that isn't known or a malformed profile name.
var ErrUsage = errors.New("unknown agent or invalid profile name")

// ValidProfile reports whether p can be used as a profile name.
func ValidProfile(p string) bool {
	return profileRe.MatchString(p)
}

// Validate checks the fields of s. Whether the profile exists is up to the caller.
func (s Spec) Validate() error {
	if _, ok := Workloads[s.Agent]; !ok {
		return ErrUsage
	}
	if !ValidProfile(s.Profile) {
		return ErrUsage
	}
	owner, name, _ := strings.Cut(s.Repo, "/")
	if !repoRe.MatchString(s.Repo) || Slugify(owner) == "" || Slugify(name) == "" {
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

// Record is what agentsbx stores about a sandbox it created.
type Record struct {
	Name      string    `json:"name"`
	Profile   string    `json:"profile"`
	Agent     string    `json:"agent"`
	Repo      string    `json:"repo"`
	Workspace string    `json:"workspace,omitempty"`
	Branch    string    `json:"branch,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ParseName recovers profile and agent from a name with no record. The rest
// is the repo slug and workspace, which can't be told apart, so it goes in Repo.
func ParseName(name string, profiles []string) (Record, bool) {
	for _, p := range profiles {
		rest, ok := strings.CutPrefix(name, p+"-")
		if !ok {
			continue
		}
		for a := range Workloads {
			if repo, ok := strings.CutPrefix(rest, a+"-"); ok && repo != "" {
				return Record{Name: name, Profile: p, Agent: a, Repo: repo}, true
			}
		}
	}
	return Record{}, false
}
