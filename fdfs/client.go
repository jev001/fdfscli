package fdfs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fdfscli/config"
	"fdfscli/log"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/schollz/progressbar/v3"
)

// 协议常量
const (
	protoCmdUploadFile   = 11
	protoCmdDownloadFile = 14
	protoCmdServerResp   = 100

	protoPkgLenSize   = 8
	protoHeaderSize   = 10
	storageIPAddrSize = 16
	storagePortSize   = 2

	maxGroupNameLen = 16
	maxFileExtLen   = 64
)

// Client FastDFS客户端
type Client struct {
	config      *config.Config
	trackerConn net.Conn
}

// NewClient 创建客户端
func NewClient(cfg *config.Config) (*Client, error) {
	log.Infof("Connecting to tracker: %s (timeout: %ds)", cfg.TrackerServer, cfg.ConnectTimeout)

	conn, err := net.DialTimeout("tcp", cfg.TrackerServer, time.Duration(cfg.ConnectTimeout)*time.Second)
	if err != nil {
		log.Errorf("Tracker connection failed: %v", err)
		return nil, fmt.Errorf("failed to connect to tracker: %w", err)
	}

	// 设置初始超时
	if err := conn.SetDeadline(time.Now().Add(time.Duration(cfg.NetworkTimeout) * time.Second)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to set deadline: %w", err)
	}

	return &Client{
		config:      cfg,
		trackerConn: conn,
	}, nil
}

// Close 关闭连接
func (c *Client) Close() error {
	if c.trackerConn != nil {
		return c.trackerConn.Close()
	}
	return nil
}

// 发送数据包
func (c *Client) sendPacket(cmd byte, data []byte) error {
	pkgLen := uint64(protoHeaderSize + len(data))
	header := []byte{
		byte(pkgLen >> 56), byte(pkgLen >> 48), byte(pkgLen >> 40), byte(pkgLen >> 32),
		byte(pkgLen >> 24), byte(pkgLen >> 16), byte(pkgLen >> 8), byte(pkgLen),
		cmd, 0,
	}

	if _, err := c.trackerConn.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	if len(data) > 0 {
		if _, err := c.trackerConn.Write(data); err != nil {
			return fmt.Errorf("failed to write data: %w", err)
		}
	}
	return nil
}

// 接收数据包
func (c *Client) recvPacket() (byte, []byte, error) {
	header := make([]byte, protoHeaderSize)
	if _, err := io.ReadFull(c.trackerConn, header); err != nil {
		return 0, nil, fmt.Errorf("failed to read header: %w", err)
	}

	pkgLen := binary.BigEndian.Uint64(header[:8])
	cmd := header[8]
	status := header[9]

	if status != 0 {
		return cmd, nil, fmt.Errorf("server returned error status: %d", status)
	}

	dataLen := pkgLen - protoHeaderSize
	if dataLen > 0 {
		data := make([]byte, dataLen)
		if _, err := io.ReadFull(c.trackerConn, data); err != nil {
			return cmd, nil, fmt.Errorf("failed to read data: %w", err)
		}
		return cmd, data, nil
	}
	return cmd, nil, nil
}

// UploadFile 上传文件（带进度条）
func (c *Client) UploadFile(localPath string, bar *progressbar.ProgressBar) (string, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to get file info: %w", err)
	}
	fileSize := fileInfo.Size()
	if fileSize <= 0 {
		return "", errors.New("file size cannot be zero")
	}

	// 获取文件扩展名
	extName := filepath.Ext(localPath)
	if len(extName) > 0 {
		extName = extName[1:]
	}
	if len(extName) > maxFileExtLen {
		extName = extName[:maxFileExtLen]
	}

	// 构建上传请求
	buf := bytes.NewBuffer([]byte{0}) // 存储路径索引（0为自动选择）
	buf.WriteString(extName)
	if len(extName) < maxFileExtLen {
		buf.Write(make([]byte, maxFileExtLen-len(extName)))
	}

	// 发送上传请求到Tracker
	if err := c.sendPacket(protoCmdUploadFile, buf.Bytes()); err != nil {
		return "", err
	}

	// 接收Tracker响应
	cmd, data, err := c.recvPacket()
	if err != nil {
		return "", err
	}
	if cmd != protoCmdServerResp {
		return "", fmt.Errorf("unexpected response cmd: %d", cmd)
	}

	// 解析Storage信息
	groupName := string(bytes.Trim(data[:maxGroupNameLen], "\x00"))
	storageIP := net.IP(data[maxGroupNameLen : maxGroupNameLen+storageIPAddrSize]).String()
	storagePort := binary.BigEndian.Uint16(data[maxGroupNameLen+storageIPAddrSize : maxGroupNameLen+storageIPAddrSize+storagePortSize])
	storageAddr := fmt.Sprintf("%s:%d", storageIP, storagePort)

	// 连接Storage
	storageConn, err := net.DialTimeout("tcp", storageAddr, time.Duration(c.config.ConnectTimeout)*time.Second)
	if err != nil {
		return "", fmt.Errorf("failed to connect to storage: %w", err)
	}
	defer storageConn.Close()
	storageConn.SetDeadline(time.Now().Add(time.Duration(c.config.NetworkTimeout) * time.Second))

	// 带进度条的文件读取
	reader := io.TeeReader(file, bar)
	fileData, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read file data: %w", err)
	}

	// 发送文件数据到Storage
	if err := sendStoragePacket(storageConn, protoCmdUploadFile, fileData); err != nil {
		return "", err
	}

	// 接收Storage响应
	respCmd, respData, err := recvStoragePacket(storageConn)
	if err != nil {
		return "", err
	}
	if respCmd != protoCmdServerResp {
		return "", fmt.Errorf("unexpected storage response cmd: %d", respCmd)
	}

	return fmt.Sprintf("%s/%s", groupName, string(respData)), nil
}

// DownloadFile 下载文件（带进度条）
func (c *Client) DownloadFile(fileID, localPath string, bar *progressbar.ProgressBar) error {
	// 解析文件ID
	groupName, remoteFile, err := parseFileID(fileID)
	if err != nil {
		return err
	}

	// 构建下载请求
	buf := bytes.NewBuffer(nil)
	groupBytes := []byte(groupName)
	buf.Write(groupBytes)
	if len(groupBytes) < maxGroupNameLen {
		buf.Write(make([]byte, maxGroupNameLen-len(groupBytes)))
	}
	buf.WriteString(remoteFile)

	// 发送请求到Tracker
	if err := c.sendPacket(protoCmdDownloadFile, buf.Bytes()); err != nil {
		return err
	}

	// 接收Tracker响应
	cmd, data, err := c.recvPacket()
	if err != nil {
		return err
	}
	if cmd != protoCmdServerResp {
		return fmt.Errorf("unexpected response cmd: %d", cmd)
	}

	// 解析Storage信息
	storageIP := net.IP(data[maxGroupNameLen : maxGroupNameLen+storageIPAddrSize]).String()
	storagePort := binary.BigEndian.Uint16(data[maxGroupNameLen+storageIPAddrSize : maxGroupNameLen+storageIPAddrSize+storagePortSize])
	storageAddr := fmt.Sprintf("%s:%d", storageIP, storagePort)

	// 连接Storage
	storageConn, err := net.DialTimeout("tcp", storageAddr, time.Duration(c.config.ConnectTimeout)*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to storage: %w", err)
	}
	defer storageConn.Close()
	storageConn.SetDeadline(time.Now().Add(time.Duration(c.config.NetworkTimeout) * time.Second))

	// 构建Storage下载请求
	reqBuf := bytes.NewBuffer(nil)
	binary.Write(reqBuf, binary.BigEndian, uint64(0)) // offset
	binary.Write(reqBuf, binary.BigEndian, uint64(0)) // size (0=full)
	reqBuf.WriteString(remoteFile)

	if err := sendStoragePacket(storageConn, protoCmdDownloadFile, reqBuf.Bytes()); err != nil {
		return err
	}

	// 接收文件头部（含大小）
	respCmd, respData, err := recvStoragePacket(storageConn)
	if err != nil {
		return err
	}
	if respCmd != protoCmdServerResp {
		return fmt.Errorf("unexpected storage response cmd: %d", respCmd)
	}
	if len(respData) < 8 {
		return errors.New("invalid file header")
	}
	fileSize := binary.BigEndian.Uint64(respData[:8])
	bar.ChangeMax64(int64(fileSize)) // 更新进度条总大小

	// 准备输出文件
	output := localPath
	if output == "" {
		output = filepath.Base(remoteFile)
	}
	outFile, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// 带进度条的写入
	writer := io.MultiWriter(outFile, bar)
	bufSize := 1024 * 1024
	readBuf := make([]byte, bufSize)
	var totalRead uint64 = 0

	for totalRead < fileSize {
		// 动态更新超时
		if err := storageConn.SetDeadline(time.Now().Add(time.Duration(c.config.NetworkTimeout) * time.Second)); err != nil {
			return fmt.Errorf("failed to update deadline: %w", err)
		}

		// 读取数据
		n, err := storageConn.Read(readBuf)
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to read data: %w", err)
		}

		// 写入数据
		if _, err := writer.Write(readBuf[:n]); err != nil {
			return fmt.Errorf("failed to write data: %w", err)
		}

		totalRead += uint64(n)
	}

	if totalRead != fileSize {
		return fmt.Errorf("incomplete download: %d/%d bytes", totalRead, fileSize)
	}
	return nil
}

// 辅助函数：解析文件ID
func parseFileID(fileID string) (groupName, remoteFile string, err error) {
	parts := bytes.SplitN([]byte(fileID), []byte("/"), 2)
	if len(parts) != 2 {
		return "", "", errors.New("invalid file ID format (expected group/filename)")
	}
	return string(parts[0]), string(parts[1]), nil
}

// 向Storage发送数据包
func sendStoragePacket(conn net.Conn, cmd byte, data []byte) error {
	pkgLen := uint64(protoHeaderSize + len(data))
	header := []byte{
		byte(pkgLen >> 56), byte(pkgLen >> 48), byte(pkgLen >> 40), byte(pkgLen >> 32),
		byte(pkgLen >> 24), byte(pkgLen >> 16), byte(pkgLen >> 8), byte(pkgLen),
		cmd, 0,
	}

	if _, err := conn.Write(header); err != nil {
		return fmt.Errorf("storage write header failed: %w", err)
	}
	if len(data) > 0 {
		if _, err := conn.Write(data); err != nil {
			return fmt.Errorf("storage write data failed: %w", err)
		}
	}
	return nil
}

// 从Storage接收数据包
func recvStoragePacket(conn net.Conn) (byte, []byte, error) {
	header := make([]byte, protoHeaderSize)
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, nil, fmt.Errorf("storage read header failed: %w", err)
	}

	pkgLen := binary.BigEndian.Uint64(header[:8])
	cmd := header[8]
	status := header[9]

	if status != 0 {
		return cmd, nil, fmt.Errorf("storage returned error status: %d", status)
	}

	dataLen := pkgLen - protoHeaderSize
	if dataLen > 0 {
		data := make([]byte, dataLen)
		if _, err := io.ReadFull(conn, data); err != nil {
			return cmd, nil, fmt.Errorf("storage read data failed: %w", err)
		}
		return cmd, data, nil
	}
	return cmd, nil, nil
}
