package cli

import "github.com/spf13/cobra"

const version = "0.1.0"

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "homectl",
		Short:   "Home server diagnostics CLI",
		Long:    "HomeCtl is a local CLI for inspecting a home server or VM environment.",
		Version: version,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	return cmd
}
