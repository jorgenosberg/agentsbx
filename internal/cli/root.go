// Package cli is the agentsbx command tree.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentsbx"
	"github.com/jorgenosberg/agentsbx/internal/mcpnone"
	"github.com/jorgenosberg/agentsbx/internal/sandbox"
	"github.com/jorgenosberg/agentsbx/internal/version"
)

const usage = "usage: agentsbx [-w workspace] [-b branch] [-c | -p] <profile> <claude|codex> <owner/repo> [-- agent args]"

// NewRoot builds the cobra command tree for the agentsbx CLI.
func NewRoot() *cobra.Command {
	var (
		spec              sandbox.Spec
		create, printName bool
	)
	root := &cobra.Command{
		Use:   "agentsbx [flags] PROFILE AGENT OWNER/REPO [-- AGENT_ARGS...]",
		Short: "Create and attach to single-repo Docker Sandboxes for coding agents",
		Long: "Creates a sandbox named <profile>-<agent>-<repo>[-<workspace>] that clones one GitHub repo, " +
			"or reattaches if it exists.\n\n" +
			"A profile is ~/.agentsbx/profiles/<profile>.env (env vars for the sandbox, such as the git identity) " +
			"and <profile>.token-cmd (one host command that prints a GitHub token, with {repo} replaced by the " +
			"repo name). Optional: <profile>.mcp names the static MCP server (default none), and " +
			"~/.agentsbx/kits/<profile>/ replaces the built-in default kit.\n\n" +
			"Set AGENTSBX_HOME to use another directory in place of $HOME.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) < 3 {
				return errors.New(usage)
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version.String(),
		RunE: func(_ *cobra.Command, args []string) error {
			spec.Profile, spec.Agent, spec.Repo = args[0], args[1], args[2]
			mode := modeAttach
			switch {
			case printName:
				mode = modeName
			case create:
				mode = modeCreate
			}
			return run(spec, mode, agentArgs(args[3:]))
		},
	}
	// Everything after the repo goes to the agent, as with getopts.
	root.Flags().SetInterspersed(false)
	root.Flags().StringVarP(&spec.Workspace, "workspace", "w", "", "workspace name, for more than one sandbox per repo (defaults to the branch name)")
	root.Flags().StringVarP(&spec.Branch, "branch", "b", "", "branch to create or check out after cloning")
	root.Flags().BoolVarP(&create, "create", "c", false, "create the sandbox but don't attach")
	root.Flags().BoolVarP(&printName, "print", "p", false, "print the sandbox name and exit")
	root.MarkFlagsMutuallyExclusive("create", "print")

	root.AddCommand(newInitCmd(), newTokenCmd(), newHardenCmd(), newLsCmd(), newRmCmd(), &cobra.Command{
		Use:   "profiles",
		Short: "List profiles",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			dir, err := Dir()
			if err != nil {
				return err
			}
			names, err := listProfiles(dir)
			if err != nil {
				return err
			}
			for _, p := range names {
				fmt.Println(p)
			}
			return nil
		},
	}, &cobra.Command{
		Use:    "mcp-none",
		Short:  "Run an MCP stdio server with no tools",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return mcpnone.Serve(os.Stdin, os.Stdout)
		},
	})
	return root
}

type mode int

const (
	modeAttach mode = iota
	modeCreate
	modeName
)

func agentArgs(rest []string) []string {
	if len(rest) > 0 && rest[0] == "--" {
		rest = rest[1:]
	}
	return rest
}

func run(spec sandbox.Spec, m mode, agent []string) error {
	name, err := spec.Name()
	if errors.Is(err, sandbox.ErrUsage) {
		return errors.New(usage)
	}
	if err != nil {
		return err
	}
	if m == modeName {
		fmt.Println(name)
		return nil
	}

	dir, err := Dir()
	if err != nil {
		return err
	}

	if exec.Command("sbx", "inspect", name).Run() == nil {
		if r, ok := loadRecord(dir, name); ok && r.Repo != spec.Repo {
			return fmt.Errorf("%s already exists for %s; pick another name with -w", name, r.Repo)
		}
		if spec.Branch != "" {
			fmt.Fprintf(os.Stderr, "agentsbx: %s exists, ignoring -b\n", name)
		}
		if m == modeCreate {
			return nil
		}
		return execve(runArgs(name, agent))
	}

	assets := filepath.Join(dir, "assets")
	prof, err := loadProfile(dir, assets, spec.Profile)
	if err != nil {
		return err
	}
	// Every sandbox gets a static MCP set; without one the agent can attach any registered server.
	ok, err := mcpRegistered(prof.MCP)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("register MCP server %s first: %s", prof.MCP, mcpAddHint(prof.MCP))
	}
	tokenCmd := strings.ReplaceAll(prof.TokenCmd, "{repo}", spec.RepoName())

	if err := agentsbx.Extract(assets); err != nil {
		return err
	}
	if err := sbx("secret", "set", "github", "--sandbox", name, "--command", tokenCmd); err != nil {
		return err
	}
	if err := sbx(createArgs(assets, prof, name, spec)...); err != nil {
		_ = exec.Command("sbx", "secret", "rm", "github", "--sandbox", name, "--force").Run()
		return err
	}
	if err := saveRecord(dir, newRecord(name, spec)); err != nil {
		fmt.Fprintf(os.Stderr, "agentsbx: save record: %v\n", err)
	}
	if m == modeCreate {
		return nil
	}
	return execve(runArgs(name, agent))
}

func createArgs(assets string, p profile, name string, s sandbox.Spec) []string {
	return []string{
		"create", "--name", name,
		"--kit", p.Kit, "--kit", filepath.Join(assets, "kits", "repo"),
		"--kit-arg", "repo=" + s.Repo, "--kit-arg", "branch=" + s.Branch,
		"--env-file", p.Env, "-e", "GH_REPO=" + s.Repo,
		"--skills", "off", "--cpus", "4", "--memory", "8g",
		"--static-mcp", p.MCP, sandbox.Workloads[s.Agent],
	}
}

func runArgs(name string, agent []string) []string {
	argv := []string{"sbx", "run", "--name", name}
	if len(agent) > 0 {
		argv = append(append(argv, "--"), agent...)
	}
	return argv
}

func mcpAddHint(server string) string {
	if server == "none" {
		exe, err := executable()
		if err != nil {
			exe = "agentsbx"
		}
		return "sbx mcp add none --command " + exe + " --args mcp-none"
	}
	return "sbx mcp add " + server + " --url <server url>"
}

func mcpRegistered(server string) (bool, error) {
	out, err := exec.Command("sbx", "mcp", "ls", "--json").Output()
	if err != nil {
		return false, fmt.Errorf("sbx mcp ls: %w", err)
	}
	type entry struct {
		Name string `json:"name"`
	}
	// sbx 0.49 prints a bare array, older versions wrap it in {"servers": [...]}.
	var servers []entry
	if err := json.Unmarshal(out, &servers); err != nil {
		var wrapped struct {
			Servers []entry `json:"servers"`
		}
		if err := json.Unmarshal(out, &wrapped); err != nil {
			return false, fmt.Errorf("sbx mcp ls: %w", err)
		}
		servers = wrapped.Servers
	}
	for _, s := range servers {
		if s.Name == server {
			return true, nil
		}
	}
	return false, nil
}

// Dir is ~/.agentsbx, with AGENTSBX_HOME standing in for $HOME when set.
func Dir() (string, error) {
	home := os.Getenv("AGENTSBX_HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		home = h
	}
	return filepath.Join(home, ".agentsbx"), nil
}

func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func sbx(args ...string) error {
	cmd := exec.Command("sbx", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sbx %s: %w", args[0], err)
	}
	return nil
}

// execve replaces this process so the terminal belongs to sbx.
func execve(argv []string) error {
	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	return syscall.Exec(bin, argv, os.Environ())
}
