package main

import (
	"fmt"
	"os"

	"github.com/menghongfei/1panel-cli/internal/cli"
	"github.com/menghongfei/1panel-cli/internal/config"
)

var version = "dev"

func main() {
	configDir, err := config.DefaultDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cmd := cli.NewRootCommand(configDir, version)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
