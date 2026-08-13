package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func registerCompareCommands(root *cobra.Command) {
	for _, op := range []string{"eq", "ne", "lt", "le", "gt", "ge"} {
		op := op
		c := &cobra.Command{
			Use:   op + " <v1> <v2>",
			Short: "compare two versions",
			Args:  cobra.ExactArgs(2),
			Run: func(cmd *cobra.Command, args []string) {
				if stripPref && addPref {
					if !quiet {
						fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
					}
					os.Exit(2)
				}
				code := compareCmd(op, args)
				os.Exit(code)
			},
		}
		root.AddCommand(c)
	}
}
