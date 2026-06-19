package main

import (
	"fmt"
	"os"

	"github.com/menghongfei/1panel-cli/internal/cli"
	"github.com/menghongfei/1panel-cli/internal/config"
)

func main() {
	configDir, err := config.DefaultDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cmd := cli.NewRootCommand(configDir)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
