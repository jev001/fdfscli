package cmd

import (
	"fdfscli/config"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile     string
	trackerAddr string
	RootCmd     = &cobra.Command{
		Use:   "fdfscli",
		Short: "A FastDFS command line client written in Go",
		Long: `fdfscli is a command line client for FastDFS, 
implementing core functionalities based on official protocols.
Supports file upload and download operations.`,
		Version: "",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Initialize configuration
			return initConfig()
		},
	}
)

// Execute executes the root command
func Execute() error {
	return RootCmd.Execute()
}

func init() {
	// Global flags
	RootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file path (default: ./fdfscli.conf)")
	RootCmd.PersistentFlags().StringVarP(&trackerAddr, "tracker", "t", "", "tracker server address (format: ip:port)")

	// Bind flags to viper
	viper.BindPFlag("tracker_server", RootCmd.PersistentFlags().Lookup("tracker"))
}

// initConfig reads in config file and ENV variables if set
func initConfig() error {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Search config in current directory
		viper.AddConfigPath(".")
		viper.SetConfigName("fdfscli")
		viper.SetConfigType("conf")
	}

	// Read environment variables that match
	viper.AutomaticEnv()

	// If a config file is found, read it
	if err := viper.ReadInConfig(); err == nil {
		// fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	} else if cfgFile != "" {
		// Only return error if config file was explicitly specified
		return fmt.Errorf("error reading config file: %w", err)
	}

	// Load configuration into struct
	return config.Load()
}
