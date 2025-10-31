package cmd

import (
	"fdfscli/config"
	"fdfscli/fdfs"
	"fdfscli/log"
	"time"

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var outputPath string

var downloadCmd = &cobra.Command{
	Use:   "download [file-id]",
	Short: "Download file from FastDFS",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		log.Infof("Starting download: %s", fileID)

		// 加载配置
		cfg, err := config.Load(cmd, trackerAddr, cfgFile)
		if err != nil {
			return err
		}

		// 初始化客户端
		client, err := fdfs.NewClient(cfg)
		if err != nil {
			return err
		}
		defer client.Close()

		// 创建进度条（先不设置总大小，后续获取后更新）
		bar := progressbar.NewOptions64(
			0, // 临时值，后续更新
			progressbar.OptionSetDescription("Downloading..."),
			progressbar.OptionShowBytes(true),
			progressbar.OptionThrottle(100*time.Millisecond),
		)

		// 执行下载
		if err := client.DownloadFile(fileID, outputPath, bar); err != nil {
			return err
		}

		log.Infof("Download successful! File saved to: %s", outputPath)
		return nil
	},
}

func init() {
	RootCmd.AddCommand(downloadCmd)
	downloadCmd.Flags().StringVarP(&outputPath, "output", "o", "", "output file path (default: current directory)")
}
