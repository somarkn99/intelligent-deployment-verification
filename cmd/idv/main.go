package main

import (
	"fmt"
	"os"

	"github.com/somarkn99/intelligent-deployment-verification/internal/cli"
)

var version = "dev"

func main() {
	cmd := cli.NewRootCommand(version)

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
