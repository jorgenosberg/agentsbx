package cli

import (
	"slices"
	"testing"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

func TestParse(t *testing.T) {
	var gotArgs []string
	cmd := NewRoot()
	cmd.RunE = func(_ *cobra.Command, args []string) error {
		gotArgs = args
		return nil
	}
	cmd.SetArgs([]string{"-b", "feat/x", "-c", "example-corp", "claude", "o/r", "--", "--continue"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	want := []string{"example-corp", "claude", "o/r", "--", "--continue"}
	if !slices.Equal(gotArgs, want) {
		t.Fatalf("got %v, want %v", gotArgs, want)
	}
	if b, _ := cmd.Flags().GetString("branch"); b != "feat/x" {
		t.Errorf("branch = %q", b)
	}
	if c, _ := cmd.Flags().GetBool("create"); !c {
		t.Error("create not set")
	}
}

func TestAgentArgs(t *testing.T) {
	if got := agentArgs([]string{"--", "--continue"}); !slices.Equal(got, []string{"--continue"}) {
		t.Errorf("got %v", got)
	}
	if got := agentArgs([]string{"--continue"}); !slices.Equal(got, []string{"--continue"}) {
		t.Errorf("got %v", got)
	}
}

func TestRunArgs(t *testing.T) {
	if got := runArgs("n", nil); !slices.Equal(got, []string{"sbx", "run", "--name", "n"}) {
		t.Errorf("got %v", got)
	}
	if got := runArgs("n", []string{"--continue"}); !slices.Equal(got, []string{"sbx", "run", "--name", "n", "--", "--continue"}) {
		t.Errorf("got %v", got)
	}
}

func TestCreateArgs(t *testing.T) {
	p := profile{Env: "/h/profiles/personal.env", Kit: "/r/kits/default", MCP: "none"}
	got := createArgs("/r", p, "personal-codex-r", sandbox.Spec{Profile: "personal", Agent: "codex", Repo: "o/r"})
	want := []string{
		"create", "--name", "personal-codex-r",
		"--kit", "/r/kits/default", "--kit", "/r/kits/repo",
		"--kit-arg", "repo=o/r", "--kit-arg", "branch=",
		"--env-file", "/h/profiles/personal.env", "-e", "GH_REPO=o/r",
		"--skills", "off", "--cpus", "4", "--memory", "8g",
		"--static-mcp", "none", "docker.io/docker/sbx-kit-codex:0.157.0",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}
