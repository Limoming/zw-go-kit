package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

var version = "v1.0.0"

func VersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "current cli version",
		Long:  "current cli version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("%s \n", version)
		},
	}
}
