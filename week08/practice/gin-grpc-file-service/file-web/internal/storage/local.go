package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// LocalStorage 本地文件存储
type LocalStorage struct {
	uploadDir string
}

// NewLocalStorage 创建本地文件存储
func NewLocalStorage(uploadDir string) *LocalStorage {
	// 确保上传目录存在
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		panic(fmt.Sprintf("failed to create upload directory: %v", err))
	}
	return &LocalStorage{
		uploadDir: uploadDir,
	}
}

// SaveWithName 使用指定文件名保存文件
func (s *LocalStorage) SaveWithName(storedName string, reader io.Reader) (string, error) {
	// 生成文件路径
	filePath := filepath.Join(s.uploadDir, storedName)

	// 创建文件
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	// 写入文件内容
	if _, err = io.Copy(dst, reader); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return filePath, nil
}

// GetFilePath 获取文件的完整路径
func (s *LocalStorage) GetFilePath(filename string) string {
	return filepath.Join(s.uploadDir, filename)
}

// GetUploadDir 获取上传目录
func (s *LocalStorage) GetUploadDir() string {
	return s.uploadDir
}
