package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"path/filepath"
	"strings"

	"gin-grpc-file-service/file-web/internal/grpcclient"
	"gin-grpc-file-service/file-web/internal/storage"
)

// FileService Web 文件服务
type FileService struct {
	storage    *storage.LocalStorage
	grpcClient *grpcclient.FileServiceClient
}

// NewFileService 创建 Web 文件服务
func NewFileService(storage *storage.LocalStorage, grpcClient *grpcclient.FileServiceClient) *FileService {
	return &FileService{
		storage:    storage,
		grpcClient: grpcClient,
	}
}

// UploadFile 上传文件
func (s *FileService) UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader) (map[string]interface{}, error) {
	// 1. 读取文件内容并计算 hash
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	hash := sha256.Sum256(fileBytes)
	hashStr := hex.EncodeToString(hash[:])

	// 2. 基于 hash 生成新文件名（取前 16 位 + 原始扩展名）
	ext := filepath.Ext(header.Filename)
	storedName := hashStr[:16] + ext

	// 3. 重置文件指针
	file.Seek(0, 0)

	// 4. 保存文件到本地（使用 hash 命名）
	filePath, err := s.storage.SaveWithName(storedName, file)
	if err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	log.Printf("File saved locally: %s (hash: %s)", filePath, hashStr)

	// 5. 获取 MIME 类型
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// 6. 调用 gRPC 服务保存文件记录
	fileInfo, err := s.grpcClient.SaveFile(
		ctx,
		header.Filename, // original_name
		storedName,      // stored_name
		filePath,        // path
		hashStr,         // hash
		mimeType,        // mime_type
		header.Size,     // size
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save file record via gRPC: %w", err)
	}

	log.Printf("File record saved via gRPC: id=%d, original_name=%s, stored_name=%s",
		fileInfo.GetId(), fileInfo.GetOriginalName(), fileInfo.GetStoredName())

	return map[string]interface{}{
		"id":            fileInfo.GetId(),
		"original_name": fileInfo.GetOriginalName(),
		"stored_name":   fileInfo.GetStoredName(),
		"path":          fileInfo.GetPath(),
		"hash":          fileInfo.GetHash(),
		"size":          fileInfo.GetSize(),
		"mime_type":     fileInfo.GetMimeType(),
		"created_at":    fileInfo.GetCreatedAt(),
		"updated_at":    fileInfo.GetUpdatedAt(),
	}, nil
}

// GetFile 查询单个文件
func (s *FileService) GetFile(ctx context.Context, id int64) (map[string]interface{}, error) {
	fileInfo, err := s.grpcClient.GetFile(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get file via gRPC: %w", err)
	}

	return map[string]interface{}{
		"id":            fileInfo.GetId(),
		"original_name": fileInfo.GetOriginalName(),
		"stored_name":   fileInfo.GetStoredName(),
		"path":          fileInfo.GetPath(),
		"hash":          fileInfo.GetHash(),
		"size":          fileInfo.GetSize(),
		"mime_type":     fileInfo.GetMimeType(),
		"created_at":    fileInfo.GetCreatedAt(),
		"updated_at":    fileInfo.GetUpdatedAt(),
	}, nil
}

// ListFiles 查询文件列表
func (s *FileService) ListFiles(ctx context.Context, page, pageSize int32) ([]map[string]interface{}, error) {
	resp, err := s.grpcClient.ListFiles(ctx, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list files via gRPC: %w", err)
	}

	var files []map[string]interface{}
	for _, f := range resp.GetFiles() {
		files = append(files, map[string]interface{}{
			"id":            f.GetId(),
			"original_name": f.GetOriginalName(),
			"stored_name":   f.GetStoredName(),
			"path":          f.GetPath(),
			"hash":          f.GetHash(),
			"size":          f.GetSize(),
			"mime_type":     f.GetMimeType(),
			"created_at":    f.GetCreatedAt(),
			"updated_at":    f.GetUpdatedAt(),
		})
	}

	return files, nil
}

// GetFilePath 获取文件在本地存储的路径
func (s *FileService) GetFilePath(storedName string) string {
	return s.storage.GetFilePath(storedName)
}

// GetFileExtension 获取文件扩展名
func GetFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	return strings.TrimPrefix(ext, ".")
}
