package main

import (
	"github.com/spf13/cobra"
)

func registerSortCommand(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use:     "sort [versions...]",
		Short:   "sort versions (stdin or args)",
		Long:    "Sorts semantic versions in ascending order.\nIf no args are provided, versions are read from stdin (one per line).",
		Example: "sort 2.0.0 1.0.0 1.2.0\n# or via stdin:\n# echo -e \"2.0.0\\n1.0.0\" | semvertool sort",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return exitError{sortCmd(args)}
		},
	})
}
