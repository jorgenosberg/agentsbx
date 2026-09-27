package main

import (
	"fmt"
	"os"

	"github.com/jorgenosberg/agentsbx/internal/cli"
)

func main() {
	if err := cli.NewRoot().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "agentsbx:", err)
		os.Exit(1)
	}
}
