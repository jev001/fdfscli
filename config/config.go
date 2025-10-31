package config

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// 配置常量
const (
	DefaultConnectTimeout = 30  // 默认连接超时（秒）
	DefaultNetworkTimeout = 60  // 默认网络超时（秒）
	MaxTimeout            = 300 // 最大超时限制（秒）
)

// Config 客户端配置
type Config struct {
	TrackerServer  string
	ConnectTimeout int
	NetworkTimeout int
}

// Load 从命令行和配置文件加载配置
func Load(cmd *cobra.Command, trackerAddr, cfgFile string) (*Config, error) {
	// 读取配置文件
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
		if err := viper.ReadInConfig(); err == nil {
			trackerAddr = viper.GetString("tracker_server")
		}
	}

	// 优先使用命令行参数
	if t, _ := cmd.Flags().GetString("tracker"); t != "" {
		trackerAddr = t
	}

	// 验证必要参数
	if trackerAddr == "" {
		return nil, errors.New("tracker server address is required (use -t or config file)")
	}

	// 读取超时参数
	connectTimeout, _ := cmd.Flags().GetInt("connect-timeout")
	networkTimeout, _ := cmd.Flags().GetInt("network-timeout")

	// 应用默认值和验证
	if connectTimeout <= 0 || connectTimeout > MaxTimeout {
		connectTimeout = DefaultConnectTimeout
	}
	if networkTimeout <= 0 || networkTimeout > MaxTimeout {
		networkTimeout = DefaultNetworkTimeout
	}

	return &Config{
		TrackerServer:  trackerAddr,
		ConnectTimeout: connectTimeout,
		NetworkTimeout: networkTimeout,
	}, nil
}
