package cmd

import (
	"fdfscli/config"
	"fdfscli/fdfs"
	"fdfscli/log"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var uploadCmd = &cobra.Command{
	Use:   "upload [local-file-path]",
	Short: "Upload file to FastDFS",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		localPath := args[0]
		log.Infof("Starting upload: %s", localPath)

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

		// 获取文件大小（用于进度条）
		fileInfo, err := os.Stat(localPath)
		if err != nil {
			return err
		}

		// 创建进度条
		bar := progressbar.NewOptions64(
			fileInfo.Size(),
			progressbar.OptionSetDescription("Uploading..."),
			progressbar.OptionShowBytes(true),
			progressbar.OptionThrottle(100*time.Millisecond),
		)

		// 执行上传
		fileID, err := client.UploadFile(localPath, bar)
		if err != nil {
			return err
		}

		log.Infof("Upload successful! File ID: %s", fileID)
		return nil
	},
}

func init() {
	RootCmd.AddCommand(uploadCmd)
}
