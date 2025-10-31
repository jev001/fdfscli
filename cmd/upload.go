package cmd

import (
	"fdfscli/config"
	"fdfscli/fdfs"
	"fmt"

	"github.com/spf13/cobra"
)

var uploadCmd = &cobra.Command{
	Use:   "upload [local-file-path]",
	Short: "Upload a file to FastDFS",
	Long:  "Upload a local file to FastDFS cluster and return the file ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		localPath := args[0]
		
		// Create client
		client, err := fdfs.NewClient(config.Get())
		if err != nil {
			return fmt.Errorf("failed to create client: %w", err)
		}
		defer client.Close()
		
		// Upload file
		fileID, err := client.UploadFile(localPath)
		if err != nil {
			return fmt.Errorf("upload failed: %w", err)
		}
		
		fmt.Printf("Upload successful! File ID:\n%s\n", fileID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)
}
