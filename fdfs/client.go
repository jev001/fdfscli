package fdfs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fdfscli/config"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

// Protocol constants
const (
	PROTO_CMD_UPLOAD_FILE        = 11
	PROTO_CMD_DOWNLOAD_FILE      = 14
	PROTO_CMD_SERVER_RESP        = 100

	PROTO_PKG_LEN_SIZE           = 8
	PROTO_HEADER_SIZE            = 10
	STORAGE_IP_ADDR_SIZE         = 16
	STORAGE_PORT_SIZE            = 2

	FDFS_GROUP_NAME_MAX_LEN      = 16
	FDFS_FILE_EXT_NAME_MAX_LEN   = 64
)

// Client represents a FastDFS client
type Client struct {
	config     *config.Config
	trackerConn net.Conn
}

// NewClient creates a new FastDFS client
func NewClient(cfg *config.Config) (*Client, error) {
	// Connect to tracker server
	conn, err := net.DialTimeout("tcp", cfg.TrackerServer, time.Duration(cfg.ConnectTimeout)*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to tracker server: %w", err)
	}

	// Set network timeout
	if err := conn.SetDeadline(time.Now().Add(time.Duration(cfg.NetworkTimeout) * time.Second)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to set network timeout: %w", err)
	}

	return &Client{
		config:     cfg,
		trackerConn: conn,
	}, nil
}

// Close closes the client connection
func (c *Client) Close() error {
	if c.trackerConn != nil {
		return c.trackerConn.Close()
	}
	return nil
}

// sendPacket sends a packet to the server
func (c *Client) sendPacket(cmd byte, data []byte) error {
	pkgLen := uint64(PROTO_HEADER_SIZE + len(data))
	header := []byte{
		byte(pkgLen >> 56), byte(pkgLen >> 48), byte(pkgLen >> 40), byte(pkgLen >> 32),
		byte(pkgLen >> 24), byte(pkgLen >> 16), byte(pkgLen >> 8), byte(pkgLen),
		cmd,
		0, // status, 0 for client requests
	}

	// Send header
	if _, err := c.trackerConn.Write(header); err != nil {
		return fmt.Errorf("failed to send header: %w", err)
	}

	// Send data if any
	if len(data) > 0 {
		if _, err := c.trackerConn.Write(data); err != nil {
			return fmt.Errorf("failed to send data: %w", err)
		}
	}

	return nil
}

// recvPacket receives a packet from the server
func (c *Client) recvPacket() (byte, []byte, error) {
	// Read header
	header := make([]byte, PROTO_HEADER_SIZE)
	if _, err := io.ReadFull(c.trackerConn, header); err != nil {
		return 0, nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Parse packet length
	pkgLen := binary.BigEndian.Uint64(header[:8])
	cmd := header[8]
	status := header[9]

	// Check status
	if status != 0 {
		return cmd, nil, fmt.Errorf("server returned error status: %d", status)
	}

	// Read data if any
	dataLen := pkgLen - PROTO_HEADER_SIZE
	if dataLen > 0 {
		data := make([]byte, dataLen)
		if _, err := io.ReadFull(c.trackerConn, data); err != nil {
			return cmd, nil, fmt.Errorf("failed to read data: %w", err)
		}
		return cmd, data, nil
	}

	return cmd, nil, nil
}

// UploadFile uploads a local file to FastDFS
func (c *Client) UploadFile(localPath string) (string, error) {
	// Open local file
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get file info
	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to get file info: %w", err)
	}
	fileSize := fileInfo.Size()
	if fileSize <= 0 {
		return "", errors.New("file size cannot be zero")
	}

	// Get file extension
	extName := filepath.Ext(localPath)
	if len(extName) > 0 {
		extName = extName[1:] // Remove the dot
	}
	if len(extName) > FDFS_FILE_EXT_NAME_MAX_LEN {
		extName = extName[:FDFS_FILE_EXT_NAME_MAX_LEN]
	}

	// Build upload request data
	buf := new(bytes.Buffer)
	
	// 1 byte for storage path index (0 for auto-selection)
	buf.WriteByte(0)
	
	// Write file extension
	extBytes := []byte(extName)
	buf.Write(extBytes)
	// Pad to maximum extension length
	if len(extBytes) < FDFS_FILE_EXT_NAME_MAX_LEN {
		buf.Write(make([]byte, FDFS_FILE_EXT_NAME_MAX_LEN-len(extBytes)))
	}

	// Send upload request to tracker
	if err := c.sendPacket(PROTO_CMD_UPLOAD_FILE, buf.Bytes()); err != nil {
		return "", err
	}

	// Receive response from tracker
	cmd, data, err := c.recvPacket()
	if err != nil {
		return "", err
	}

	if cmd != PROTO_CMD_SERVER_RESP {
		return "", fmt.Errorf("received unknown response command: %d", cmd)
	}

	if len(data) < FDFS_GROUP_NAME_MAX_LEN+STORAGE_IP_ADDR_SIZE+STORAGE_PORT_SIZE {
		return "", errors.New("invalid response data format")
	}

	// Parse response data
	groupName := string(bytes.Trim(data[:FDFS_GROUP_NAME_MAX_LEN], "\x00"))
	storageIP := net.IP(data[FDFS_GROUP_NAME_MAX_LEN : FDFS_GROUP_NAME_MAX_LEN+STORAGE_IP_ADDR_SIZE]).String()
	storagePort := binary.BigEndian.Uint16(data[FDFS_GROUP_NAME_MAX_LEN+STORAGE_IP_ADDR_SIZE : FDFS_GROUP_NAME_MAX_LEN+STORAGE_IP_ADDR_SIZE+STORAGE_PORT_SIZE])
	fileId := string(data[FDFS_GROUP_NAME_MAX_LEN+STORAGE_IP_ADDR_SIZE+STORAGE_PORT_SIZE:])

	// Connect to storage server
	storageAddr := fmt.Sprintf("%s:%d", storageIP, storagePort)
	storageConn, err := net.DialTimeout("tcp", storageAddr, time.Duration(c.config.ConnectTimeout)*time.Second)
	if err != nil {
		return "", fmt.Errorf("failed to connect to storage server: %w", err)
	}
	defer storageConn.Close()

	// Set storage timeout
	if err := storageConn.SetDeadline(time.Now().Add(time.Duration(c.config.NetworkTimeout) * time.Second)); err != nil {
		return "", fmt.Errorf("failed to set storage timeout: %w", err)
	}

	// Read file content
	fileData := make([]byte, fileSize)
	if _, err := io.ReadFull(file, fileData); err != nil {
		return "", fmt.Errorf("failed to read file content: %w", err)
	}

	// Send file data to storage
	if err := sendStoragePacket(storageConn, PROTO_CMD_UPLOAD_FILE, fileData); err != nil {
		return "", err
	}

	// Receive response from storage
	respCmd, respData, err := recvStoragePacket(storageConn)
	if err != nil {
		return "", err
	}

	if respCmd != PROTO_CMD_SERVER_RESP {
		return "", fmt.Errorf("received unknown storage response command: %d", respCmd)
	}

	// Full file ID is groupName + "/" + fileId
	fullFileId := fmt.Sprintf("%s/%s", groupName, string(respData))
	return fullFileId, nil
}

// DownloadFile downloads a file from FastDFS
func (c *Client) DownloadFile(fileID, localPath string) error {
	// Parse group and file path
	groupName, remoteFile, err := parseFileID(fileID)
	if err != nil {
		return err
	}

	// Build download request data
	buf := new(bytes.Buffer)
	
	// Write group name
	groupBytes := []byte(groupName)
	buf.Write(groupBytes)
	if len(groupBytes) < FDFS_GROUP_NAME_MAX_LEN {
		buf.Write(make([]byte, FDFS_GROUP_NAME_MAX_LEN-len(groupBytes)))
	}
	
	// Write remote file path
	buf.WriteString(remoteFile)

	// Send download request to tracker
	if err := c.sendPacket(PROTO_CMD_DOWNLOAD_FILE, buf.Bytes()); err != nil {
		return err
	}

	// Receive response from tracker
	cmd, data, err := c.recvPacket()
	if err != nil {
		return err
	}

	if cmd != PROTO_CMD_SERVER_RESP {
		return fmt.Errorf("received unknown response command: %d", cmd)
	}

	if len(data) < STORAGE_IP_ADDR_SIZE+STORAGE_PORT_SIZE {
		return errors.New("invalid response data format")
	}

	// Parse storage address
	storageIP := net.IP(data[:STORAGE_IP_ADDR_SIZE]).String()
	storagePort := binary.BigEndian.Uint16(data[STORAGE_IP_ADDR_SIZE : STORAGE_IP_ADDR_SIZE+STORAGE_PORT_SIZE])

	// Connect to storage server
	storageAddr := fmt.Sprintf("%s:%d", storageIP, storagePort)
	storageConn, err := net.DialTimeout("tcp", storageAddr, time.Duration(c.config.ConnectTimeout)*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to storage server: %w", err)
	}
	defer storageConn.Close()

	// Set storage timeout
	if err := storageConn.SetDeadline(time.Now().Add(time.Duration(c.config.NetworkTimeout) * time.Second)); err != nil {
		return fmt.Errorf("failed to set storage timeout: %w", err)
	}

	// Send download request to storage
	downloadOffset := uint64(0)
	downloadSize := uint64(0) // 0 means download entire file
	
	downloadBuf := new(bytes.Buffer)
	binary.Write(downloadBuf, binary.BigEndian, downloadOffset)
	binary.Write(downloadBuf, binary.BigEndian, downloadSize)
	downloadBuf.WriteString(remoteFile)
	
	if err := sendStoragePacket(storageConn, PROTO_CMD_DOWNLOAD_FILE, downloadBuf.Bytes()); err != nil {
		return err
	}

	// Receive file data
	respCmd, fileData, err := recvStoragePacket(storageConn)
	if err != nil {
		return err
	}

	if respCmd != PROTO_CMD_SERVER_RESP {
		return fmt.Errorf("received unknown storage response command: %d", respCmd)
	}

	// Create local directories if needed
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	// Create output file
	outFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Write file content
	if _, err := outFile.Write(fileData); err != nil {
		return fmt.Errorf("failed to write file content: %w", err)
	}

	return nil
}

// parseFileID splits file ID into group name and remote file path
func parseFileID(fileID string) (groupName, remoteFile string, err error) {
	parts := bytes.SplitN([]byte(fileID), []byte("/"), 2)
	if len(parts) != 2 {
		return "", "", errors.New("invalid file ID format, should be group/filename")
	}
	return string(parts[0]), string(parts[1]), nil
}

// sendStoragePacket sends a packet to storage server
func sendStoragePacket(conn net.Conn, cmd byte, data []byte) error {
	pkgLen := uint64(PROTO_HEADER_SIZE + len(data))
	header := []byte{
		byte(pkgLen >> 56), byte(pkgLen >> 48), byte(pkgLen >> 40), byte(pkgLen >> 32),
		byte(pkgLen >> 24), byte(pkgLen >> 16), byte(pkgLen >> 8), byte(pkgLen),
		cmd,
		0, // status
	}

	if _, err := conn.Write(header); err != nil {
		return fmt.Errorf("failed to send storage header: %w", err)
	}

	if len(data) > 0 {
		if _, err := conn.Write(data); err != nil {
			return fmt.Errorf("failed to send storage data: %w", err)
		}
	}

	return nil
}

// recvStoragePacket receives a packet from storage server
func recvStoragePacket(conn net.Conn) (byte, []byte, error) {
	header := make([]byte, PROTO_HEADER_SIZE)
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, nil, fmt.Errorf("failed to read storage header: %w", err)
	}

	pkgLen := binary.BigEndian.Uint64(header[:8])
	cmd := header[8]
	status := header[9]

	if status != 0 {
		return cmd, nil, fmt.Errorf("storage returned error status: %d", status)
	}

	dataLen := pkgLen - PROTO_HEADER_SIZE
	if dataLen > 0 {
		data := make([]byte, dataLen)
		if _, err := io.ReadFull(conn, data); err != nil {
			return cmd, nil, fmt.Errorf("failed to read storage data: %w", err)
		}
		return cmd, data, nil
	}

	return cmd, nil, nil
}
