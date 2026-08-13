package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func registerSortCommand(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use:     "sort [versions...]",
		Short:   "sort versions (stdin or args)",
		Long:    "Sorts semantic versions in ascending order. If no args are provided, versions are read from stdin (one per line).",
		Example: "sort 2.0.0 1.0.0 1.2.0\n# or via stdin:\n# echo -e \"2.0.0\\n1.0.0\" | semvertool sort",
		Args:    cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(ExitBadArgs)
			}
			os.Exit(sortCmd(args))
		},
	})
}
