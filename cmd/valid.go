package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func registerValidCommand(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use:   "valid <versions...>",
		Short: "validate one or more versions",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			if stripPref && addPref {
				if !quiet {
					fmt.Fprintln(os.Stderr, "--strip-prefix and --add-prefix are mutually exclusive")
				}
				os.Exit(2)
			}
			os.Exit(validCmd(args))
		},
	})
}
