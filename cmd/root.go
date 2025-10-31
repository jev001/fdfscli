package cmd

import (
	"fdfscli/config"
	"fdfscli/log"

	"github.com/spf13/cobra"
)

var (
	cfgFile     string
	trackerAddr string
	logLevel    string
	logFile     string
)

// RootCmd 根命令定义
var RootCmd = &cobra.Command{
	Use:   "fdfscli",
	Short: "A FastDFS command-line client",
	Long:  "A lightweight FastDFS client implemented in Go, supporting upload and download with progress tracking.",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// 初始化日志
		log.Init(logLevel, logFile)
	},
}

func init() {
	// 全局参数
	RootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "fdfscli.conf", "config file path")
	RootCmd.PersistentFlags().StringVarP(&trackerAddr, "tracker", "t", "", "tracker server address (ip:port)")
	RootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level (debug, info, warn, error)")
	RootCmd.PersistentFlags().StringVar(&logFile, "log-file", "", "log file path (default: stderr)")

	// 超时参数
	RootCmd.PersistentFlags().IntP("connect-timeout", "", config.DefaultConnectTimeout, "connection timeout in seconds")
	RootCmd.PersistentFlags().IntP("network-timeout", "", config.DefaultNetworkTimeout, "network timeout in seconds")
}
