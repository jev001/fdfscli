package cmd

import (
	"fdfscli/config"
	"fdfscli/fdfs"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
)

var outputPath string

var downloadCmd = &cobra.Command{
	Use:   "download [file-id]",
	Short: "Download a file from FastDFS",
	Long:  "Download a file from FastDFS cluster using the file ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		localPath := outputPath

		// Create default output path if not specified
		if localPath == "" {
			// Extract filename from file ID
			filename := filepath.Base(fileID)
			localPath = fmt.Sprintf("./%s", filename)
		}

		// Create client
		client, err := fdfs.NewClient(config.Get())
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}
		defer client.Close()

		// Download file
		if err := client.DownloadFile(fileID, localPath); err != nil {
			return fmt.Errorf("download failed: %w", err)
		}

		absPath, _ := filepath.Abs(localPath)
		fmt.Printf("Download successful! File saved to:\n%s\n", absPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(downloadCmd)
	downloadCmd.Flags().StringVarP(&outputPath, "output", "o", "", "output file path")
}
