package cmd

import (
	v1 "github.com/infinitas-plus/zw-go-kit/template/v1"
	"github.com/spf13/cobra"
)

var (
	projectName string
)

func init() {
	template.PersistentFlags().StringVarP(&projectName, "name", "n", "demo", "project name")
}

var template = &cobra.Command{
	Use:   "template",
	Short: "generate server from skeleton",
	Run: func(cmd *cobra.Command, args []string) {
		v1.Generate(&v1.Option{
			ProjectName: projectName,
		})
	},
}

func TemplateCmd() *cobra.Command {
	return template
}
