package config

import (
	"errors"
	"time"

	"github.com/spf13/viper"
)

var configInstance *Config

// Config represents the client configuration
type Config struct {
	TrackerServer  string
	ConnectTimeout int
	NetworkTimeout int
}

// Load loads configuration from various sources
func Load() error {
	configInstance = &Config{
		TrackerServer:  viper.GetString("tracker_server"),
		ConnectTimeout: viper.GetInt("connect_timeout"),
		NetworkTimeout: viper.GetInt("network_timeout"),
	}
	
	// Set default values
	if configInstance.ConnectTimeout <= 0 {
		configInstance.ConnectTimeout = 30 // 30 seconds
	}
	if configInstance.NetworkTimeout <= 0 {
		configInstance.NetworkTimeout = 60 // 60 seconds
	}
	
	// Validate required fields
	if configInstance.TrackerServer == "" {
		return errors.New("tracker server address is required (use -t or config file)")
	}
	
	return nil
}

// Get returns the configuration instance
func Get() *Config {
	return configInstance
}
