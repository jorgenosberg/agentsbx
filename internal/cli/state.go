package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

func recordPath(dir, name string) string {
	return filepath.Join(dir, "sandboxes", name+".json")
}

func saveRecord(dir string, r sandbox.Record) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	p := recordPath(dir, r.Name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o644)
}

func loadRecord(dir, name string) (sandbox.Record, bool) {
	data, err := os.ReadFile(recordPath(dir, name))
	if err != nil {
		return sandbox.Record{}, false
	}
	var r sandbox.Record
	if json.Unmarshal(data, &r) != nil || r.Name != name {
		return sandbox.Record{}, false
	}
	return r, true
}

// Entry is one sandbox in `agentsbx ls --json`: sbx's state plus the agentsbx record.
type Entry struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Profile    string `json:"profile"`
	Agent      string `json:"agent"`
	Repo       string `json:"repo"`
	Workspace  string `json:"workspace"`
	Branch     string `json:"branch"`
	Managed    bool   `json:"managed"`
	CPUs       int    `json:"cpus"`
	Memory     string `json:"memory"`
	CreatedAt  string `json:"created_at"`
	LastUsedAt string `json:"last_used_at"`
}

type sbxSandbox struct {
	Name       string `json:"name"`
	Agent      string `json:"agent"`
	Status     string `json:"status"`
	CPUs       int    `json:"cpus"`
	Memory     string `json:"memory"`
	CreatedAt  string `json:"created_at"`
	LastUsedAt string `json:"last_used_at"`
}

func listSandboxes() ([]sbxSandbox, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("sbx", "ls", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("sbx ls: %w: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	// sbx may print "Starting sandboxd daemon..." before the JSON.
	if i := bytes.IndexByte(out, '{'); i > 0 {
		out = out[i:]
	}
	var resp struct {
		Sandboxes []sbxSandbox `json:"sandboxes"`
	}
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("sbx ls: %w", err)
	}
	return resp.Sandboxes, nil
}

func entries(dir string, list []sbxSandbox) []Entry {
	out := make([]Entry, 0, len(list))
	for _, s := range list {
		e := Entry{
			Name: s.Name, Status: s.Status, Agent: s.Agent,
			CPUs: s.CPUs, Memory: s.Memory, CreatedAt: s.CreatedAt, LastUsedAt: s.LastUsedAt,
		}
		r, ok := loadRecord(dir, s.Name)
		e.Managed = ok
		if !ok {
			r, ok = sandbox.ParseName(s.Name)
		}
		if ok {
			e.Profile, e.Agent, e.Repo, e.Workspace, e.Branch = r.Profile, r.Agent, r.Repo, r.Workspace, r.Branch
		}
		out = append(out, e)
	}
	return out
}

func newLsCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List sandboxes with the profile, repo, and branch they were created with",
		Long: "List sandboxes with the profile, repo, and branch they were created with. " +
			"For sandboxes created before agentsbx kept records, profile and agent come from the name " +
			"and repo is the rest of the name.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			dir, err := Dir()
			if err != nil {
				return err
			}
			list, err := listSandboxes()
			if err != nil {
				return err
			}
			es := entries(dir, list)
			if asJSON {
				return json.NewEncoder(os.Stdout).Encode(map[string][]Entry{"sandboxes": es})
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tPROFILE\tAGENT\tREPO\tBRANCH\tSTATUS")
			for _, e := range es {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", e.Name, e.Profile, e.Agent, e.Repo, e.Branch, e.Status)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

func newRmCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "rm NAME...",
		Short: "Remove sandboxes and their records",
		Long:  "Remove sandboxes with sbx rm, which also deletes their scoped GitHub secret, then delete the agentsbx records.",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, names []string) error {
			dir, err := Dir()
			if err != nil {
				return err
			}
			args := []string{"rm"}
			if force {
				args = append(args, "--force")
			}
			if err := sbx(append(args, names...)...); err != nil {
				return err
			}
			for _, n := range names {
				// sbx rm can exit 0 after a declined prompt, so only drop records for sandboxes that are gone.
				if exec.Command("sbx", "inspect", n).Run() == nil {
					continue
				}
				if err := os.Remove(recordPath(dir, n)); err != nil && !errors.Is(err, os.ErrNotExist) {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "skip the confirmation prompt")
	return cmd
}

func newRecord(name string, s sandbox.Spec) sandbox.Record {
	return sandbox.Record{
		Name: name, Profile: s.Profile, Agent: s.Agent, Repo: s.Repo,
		Workspace: s.Workspace, Branch: s.Branch, CreatedAt: time.Now().UTC(),
	}
}
