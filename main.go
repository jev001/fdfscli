package main

import (
	"fdfscli/cmd"
	"fmt"
)

// Version information, will be replaced during build
var version = "dev"

func main() {
	// Inject version information into root command
	cmd.RootCmd.Version = version
	cmd.RootCmd.SetVersionTemplate("fdfscli {{.Version}}\n")

	if err := cmd.RootCmd.Execute(); err != nil {
		fmt.Printf("Command execution failed: %v\n", err)
	}
}
