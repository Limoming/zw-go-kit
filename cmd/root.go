package cmd

import "github.com/spf13/cobra"

func NewRootCli() *cobra.Command {
	return &cobra.Command{
		Use:   "zw",
		Short: "A tool for the Team Developers",
		Long:  "Make the Developer's Life Plus",
	}
}
