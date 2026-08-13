package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func registerSortCommand(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use:   "sort [versions...]",
		Short: "sort versions (stdin or args)",
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(2)
			}
			os.Exit(sortCmd(args))
		},
	})
}
