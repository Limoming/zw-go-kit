package main

import "github.com/infinitas-plus/zw-go-kit/cmd"

func main() {
	root := cmd.NewRootCli()
	// add some child command into root
	root.AddCommand(cmd.VersionCmd(), cmd.TemplateCmd())
	err := root.Execute()
	if err != nil {
		panic(err)
	}
}
