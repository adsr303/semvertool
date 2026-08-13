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
			Use:     op + " <v1> <v2>",
			Short:   "compare two versions",
			Long:    "Compare two semantic versions using the specified operator (eq, ne, lt, le, gt, ge). Returns exit code 0 on true, 1 on false, 2 for bad args, 3 for invalid semver.",
			Example: op + " 1.2.3 1.2.3  # exit 0\n" + op + " 1.2.3 1.2.4  # exit 1",
			Args:    cobra.ExactArgs(2),
			Run: func(cmd *cobra.Command, args []string) {
				if stripPref && addPref {
					if !quiet {
						fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
					}
					os.Exit(ExitBadArgs)
				}
				code := compareCmd(op, args)
				os.Exit(code)
			},
		}
		root.AddCommand(c)
	}
}
