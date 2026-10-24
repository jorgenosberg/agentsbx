package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// hardenSettings is the one-time host setup that follows the network policy, run in order.
var hardenSettings = [][]string{
	// Sandboxes could otherwise sign and push with host SSH keys.
	{"settings", "set", "ssh.agentForwardingEnabled", "false"},
	{"settings", "set", "skills.defaultMode", "off"},
	{"settings", "set", "clipboard.imagePaste", "false"},
	{"settings", "set", "claude.remoteControl", "false"},
	// Only Docker's own kits from remote sources; local kits stay allowed for this repo.
	{"settings", "set", "kit.allowedSources", `["docker.io/docker/"]`},
	{"daemon", "restart"},
	{"policy", "ls"},
}

// networkLockedDown reports whether the only global network rule is the default deny.
func networkLockedDown(lsJSON []byte) (bool, error) {
	var ls struct {
		Rules []struct {
			ID           string `json:"id"`
			Scope        string `json:"scope"`
			ResourceType string `json:"resource_type"`
			Decision     string `json:"decision"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(lsJSON, &ls); err != nil {
		return false, fmt.Errorf("sbx policy ls: %w", err)
	}
	n := 0
	for _, r := range ls.Rules {
		if r.ResourceType != "network" || r.Scope != "global" {
			continue
		}
		if r.ID != "default-deny-all" || r.Decision != "deny" {
			return false, nil
		}
		n++
	}
	return n == 1, nil
}

func lockedDown(h host) (bool, error) {
	out, err := h.sbxOutput("policy", "ls", "--json")
	if err != nil {
		return false, err
	}
	return networkLockedDown(out)
}

// runHarden sets the global network policy to deny-all and applies the other host settings.
func runHarden(h host, w io.Writer) error {
	locked, err := lockedDown(h)
	if err != nil {
		return err
	}
	if locked {
		fmt.Fprintln(w, "network policy is already deny-all, leaving it as it is")
	} else {
		if err := h.sbx("policy", "reset", "--force"); err != nil {
			return err
		}
		// Since sbx 0.47 the daemon asks for a policy on the first command after a
		// reset, so init can fail as already done. Judge by the resulting policy.
		if err := h.sbx("policy", "init", "deny-all"); err != nil {
			if ok, lerr := lockedDown(h); lerr != nil || !ok {
				return fmt.Errorf("%w; the network policy isn't deny-all, so choose Locked Down if sbx asks and run harden again", err)
			}
		}
	}
	for _, step := range hardenSettings {
		if err := h.sbx(step...); err != nil {
			return err
		}
	}
	return nil
}

func newHardenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "harden",
		Short: "Apply one-time host settings (deny-all policy, no SSH agent forwarding, no shared skills)",
		Long: "Apply one-time host settings. If the global network policy isn't exactly deny-all, " +
			"it is reset first, which clears every local policy rule and stops running sandboxes. " +
			"The daemon restart at the end also stops running sandboxes.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runHarden(defaultHost(), cmd.OutOrStdout())
		},
	}
}
