package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

// shellUnsafe can't appear in a vault name that goes inside the token command's double quotes.
const shellUnsafe = "\"$`\\\n"

func envFile(name, email string) string {
	return strings.Join([]string{
		"GIT_AUTHOR_NAME=" + name,
		"GIT_AUTHOR_EMAIL=" + email,
		"GIT_COMMITTER_NAME=" + name,
		"GIT_COMMITTER_EMAIL=" + email,
		"GH_PROMPT_DISABLED=1",
		"GH_NO_UPDATE_NOTIFIER=1",
		"GH_TELEMETRY=false",
		"",
	}, "\n")
}

func opTokenCmd(vault string) string {
	return fmt.Sprintf("op read \"op://%s/gh-pat-{repo}/password\"\n", vault)
}

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [PROFILE]",
		Short: "Set up a profile, harden the host and create a token, step by step",
		Long: "Asks for the git identity and where tokens live (1Password by default), writes " +
			"~/.agentsbx/profiles/<profile>.env and .token-cmd, optionally runs harden, registers the " +
			"`none` MCP server, and can create the first repo token. Every step can be skipped.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := Dir()
			if err != nil {
				return err
			}
			var name string
			if len(args) > 0 {
				name = args[0]
			}
			return runInit(newPrompter(cmd.InOrStdin(), cmd.OutOrStdout()), defaultHost(), dir, name)
		},
	}
}

func runInit(p *prompter, h host, dir, name string) error {
	var err error
	if name == "" {
		if name, err = p.ask("Profile name", "personal"); err != nil {
			return err
		}
	}
	if !sandbox.ValidProfile(name) {
		return fmt.Errorf("invalid profile name %q: use lowercase letters, digits, - and _", name)
	}
	base := filepath.Join(dir, "profiles", name)

	tokenCmd, err := writeProfile(p, h, base)
	if err != nil {
		return err
	}

	if ok, err := p.confirm("Run harden now? It restarts the sbx daemon, and resets policy rules unless they're already deny-all", false); err != nil {
		return err
	} else if ok {
		if err := runHarden(h, p.out); err != nil {
			return err
		}
	}

	if err := ensureNoneMCP(p, h); err != nil {
		return err
	}

	repo, err := chooseRepo(p, h)
	if err != nil {
		return err
	}
	if repo != "" {
		if err := setupToken(p, h, tokenCmd, repo); err != nil {
			return err
		}
		fmt.Fprintf(p.out, "\nStart it with: agentsbx %s claude %s\n", name, repo)
		return nil
	}
	fmt.Fprintf(p.out, "\nNext: agentsbx token %s owner/repo, then agentsbx %s claude owner/repo\n", name, name)
	return nil
}

// chooseRepo asks for an existing repo or creates a new one, and returns it.
// Empty means the user skipped.
func chooseRepo(p *prompter, h host) (string, error) {
	choice, err := p.ask("First repo: 1 = existing, 2 = create a new one, empty = skip", "")
	if err != nil || choice == "" {
		return "", err
	}
	if choice != "1" && choice != "2" {
		return "", fmt.Errorf("pick 1, 2 or nothing, not %q", choice)
	}
	repo, err := p.ask("Repo (owner/name)", "")
	if err != nil {
		return "", err
	}
	if err := validRepo(repo); err != nil {
		return "", err
	}
	if choice == "2" {
		return repo, createRepo(p, h, repo)
	}
	return repo, nil
}

func validRepo(repo string) error {
	return sandbox.Spec{Profile: "x", Agent: "claude", Repo: repo}.Validate()
}

// createRepo makes a private repo with a README, so the sandbox has something to clone.
func createRepo(p *prompter, h host, repo string) error {
	if err := validRepo(repo); err != nil {
		return err
	}
	ok, err := p.confirm("Create private repo "+repo+" on GitHub with your gh login", true)
	if err != nil || !ok {
		return errors.Join(err, errors.New("repo not created"))
	}
	return h.createRepo(repo)
}

// writeProfile writes the env and token-cmd files, or reuses existing ones,
// and returns the profile's token command.
func writeProfile(p *prompter, h host, base string) (string, error) {
	_, envErr := os.Stat(base + ".env")
	if envErr == nil {
		reuse, err := p.confirm("Profile exists. Keep it as it is", true)
		if err != nil {
			return "", err
		}
		if reuse {
			raw, err := os.ReadFile(base + ".token-cmd")
			if err != nil {
				return "", fmt.Errorf("profile %s: %w", filepath.Base(base), err)
			}
			return strings.TrimSpace(string(raw)), nil
		}
	} else if !errors.Is(envErr, os.ErrNotExist) {
		return "", envErr
	}

	gitName, err := p.ask("Git name", h.gitConfig("user.name"))
	if err != nil {
		return "", err
	}
	gitEmail, err := p.ask("Git email", h.gitConfig("user.email"))
	if err != nil {
		return "", err
	}
	if gitName == "" || gitEmail == "" {
		return "", errors.New("git name and email are required")
	}
	vault, err := p.ask("1Password vault for tokens (empty to type your own token command)", "")
	if err != nil {
		return "", err
	}
	var tokenCmd string
	switch {
	case vault == "":
		if tokenCmd, err = p.ask("Token command (prints a token, {repo} is the repo name)", ""); err != nil {
			return "", err
		}
		if tokenCmd == "" {
			return "", errors.New("a token command is required")
		}
		tokenCmd += "\n"
	case strings.ContainsAny(vault, shellUnsafe):
		return "", fmt.Errorf("vault name can't contain any of %q", shellUnsafe)
	default:
		tokenCmd = opTokenCmd(vault)
	}

	if err := os.MkdirAll(filepath.Dir(base), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(base+".env", []byte(envFile(gitName, gitEmail)), 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(base+".token-cmd", []byte(tokenCmd), 0o600); err != nil {
		return "", err
	}
	fmt.Fprintf(p.out, "Wrote %s.env and %s.token-cmd\n", base, base)
	return strings.TrimSpace(tokenCmd), nil
}

func ensureNoneMCP(p *prompter, h host) error {
	ok, err := h.mcpRegistered("none")
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	exe, err := h.exe()
	if err != nil {
		return err
	}
	add, err := p.confirm("Register the empty `none` MCP server every sandbox needs", true)
	if err != nil || !add {
		return err
	}
	return h.sbx("mcp", "add", "none", "--command", exe, "--args", "mcp-none")
}
