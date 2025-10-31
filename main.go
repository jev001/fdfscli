package main

import (
	"fdfscli/cmd"
	"fdfscli/log"
	"os"
)

var version = "dev" // 构建时通过ldflags注入

func main() {
	// 设置版本信息
	cmd.RootCmd.Version = version
	cmd.RootCmd.SetVersionTemplate("fdfscli {{.Version}}\n")

	// 执行根命令
	if err := cmd.RootCmd.Execute(); err != nil {
		log.Errorf("Command execution failed: %v", err)
		os.Exit(1)
	}
}
