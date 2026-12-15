// Command gendocs renders help without invoking any command handlers.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jorgenosberg/agentsbx/internal/cli"
	"github.com/jorgenosberg/agentsbx/internal/sandbox"
)

func main() {
	root := cli.NewRoot()
	root.InitDefaultCompletionCmd()
	fmt.Println("---\ntitle: CLI reference\n---")
	agents := slices.Sorted(maps.Keys(sandbox.Workloads))
	fmt.Printf("\nPut launch flags before the profile. Supported agents are `%s`.\n", strings.Join(agents, "`, `"))
	fmt.Println("\nReview [host changes](../../getting-started/installation/) before hardening. Save and push work before [removal](../../guides/workspaces/#remove-a-sandbox). The token wizard's `--new` option creates a private GitHub repository with your host login.")
	for _, cmd := range append([]*cobra.Command{root}, root.Commands()...) {
		if !cmd.IsAvailableCommand() && cmd != root {
			continue
		}
		cmd.InitDefaultHelpFlag()
		cmd.InitDefaultVersionFlag()
		usage := cmd.UseLine()
		if cmd.HasAvailableSubCommands() && cmd != root {
			var names []string
			for _, sub := range cmd.Commands() {
				if sub.IsAvailableCommand() {
					names = append(names, sub.Name())
				}
			}
			usage = cmd.CommandPath() + " " + strings.Join(names, "|")
		}
		fmt.Printf("\n## %s\n\n%s\n\n```text\n%s\n%s```\n", cmd.CommandPath(), cmd.Short, usage, cmd.Flags().FlagUsages())
	}
}
