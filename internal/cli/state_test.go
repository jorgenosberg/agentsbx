package cli

import (
	"testing"

	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

func TestEntries(t *testing.T) {
	dir := t.TempDir()
	spec := sandbox.Spec{Profile: "personal", Agent: "codex", Repo: "o/my-repo", Branch: "feat/x"}
	if err := saveRecord(dir, newRecord("personal-codex-my-repo-feat-x", spec)); err != nil {
		t.Fatal(err)
	}
	es := entries(dir, []string{"example-corp", "personal"}, []sbxSandbox{
		{Name: "personal-codex-my-repo-feat-x", Agent: "sbx-kit-codex", Status: "running"},
		{Name: "example-corp-claude-some-repo", Agent: "sbx-kit-claude", Status: "stopped"},
		{Name: "claude-scratch", Agent: "claude", Status: "stopped"},
	})
	if e := es[0]; !e.Managed || e.Repo != "o/my-repo" || e.Branch != "feat/x" || e.Agent != "codex" || e.Status != "running" {
		t.Errorf("recorded: %+v", e)
	}
	if e := es[1]; e.Managed || e.Profile != "example-corp" || e.Repo != "some-repo" {
		t.Errorf("parsed: %+v", e)
	}
	if e := es[2]; e.Profile != "" || e.Agent != "claude" {
		t.Errorf("foreign: %+v", e)
	}
}
