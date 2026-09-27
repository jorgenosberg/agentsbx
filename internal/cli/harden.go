package cli

import "github.com/spf13/cobra"

// hardenSteps is the one-time host setup, run in order.
var hardenSteps = [][]string{
	// Global policy: nothing allowed. Kits add per-sandbox rules on top.
	{"policy", "reset", "--force"},
	{"policy", "init", "deny-all"},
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

func newHardenCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "harden",
		Short: "Apply one-time host settings (deny-all policy, no SSH agent forwarding, no shared skills)",
		Long:  "Apply one-time host settings. Stops running sandboxes and clears every local policy rule.",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			for _, step := range hardenSteps {
				if err := sbx(step...); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
