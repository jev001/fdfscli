package fdfs

import (
	"fdfscli/config"
	"os"
	"testing"
)

// Note: These tests require a running FastDFS cluster
// Configure your test environment in test_config.conf

func setupTestConfig() *config.Config {
	return &config.Config{
		TrackerServer:  "127.0.0.1:22122", // Update with your tracker address
		ConnectTimeout: 30,
		NetworkTimeout: 60,
	}
}

func TestClientConnection(t *testing.T) {
	cfg := setupTestConfig()
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()
}

func TestUploadAndDownload(t *testing.T) {
	cfg := setupTestConfig()
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Create a test file
	testContent := []byte("FastDFS CLI test file content")
	testFile := "test_upload.txt"
	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(testFile)

	// Test upload
	fileID, err := client.UploadFile(testFile)
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}
	if fileID == "" {
		t.Error("Upload returned empty file ID")
	}
	t.Logf("Uploaded file ID: %s", fileID)

	// Test download
	downloadFile := "test_download.txt"
	defer os.Remove(downloadFile)
	
	if err := client.DownloadFile(fileID, downloadFile); err != nil {
		t.Fatalf("Download failed: %v", err)
	}

	// Verify content
 downloadedContent, err := os.ReadFile(downloadFile)
	if err != nil {
		t.Fatalf("Failed to read downloaded file: %v", err)
	}
	
	if string(downloadedContent) != string(testContent) {
		t.Error("Downloaded file content does not match original")
	}
}

func TestInvalidFileIDDownload(t *testing.T) {
	cfg := setupTestConfig()
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Test with invalid file ID
	invalidFileID := "invalid_group/invalid_path"
	err = client.DownloadFile(invalidFileID, "should_fail.txt")
	if err == nil {
		t.Error("Expected error for invalid file ID, got nil")
	}
}

func TestInvalidTrackerAddress(t *testing.T) {
	// Use a non-existent tracker address
	cfg := &config.Config{
		TrackerServer:  "127.0.0.1:9999",
		ConnectTimeout: 5,
		NetworkTimeout: 5,
	}
	
	_, err := NewClient(cfg)
	if err == nil {
		t.Error("Expected error for invalid tracker address, got nil")
	}
}
