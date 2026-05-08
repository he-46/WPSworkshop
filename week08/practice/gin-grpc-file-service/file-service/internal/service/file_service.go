package service

import (
	"fmt"

	"gin-grpc-file-service/file-service/internal/model"
	"gin-grpc-file-service/file-service/internal/repository"
)

// FileService 文件服务
type FileService struct {
	repo *repository.FileRepository
}

// NewFileService 创建文件服务
func NewFileService(repo *repository.FileRepository) *FileService {
	return &FileService{
		repo: repo,
	}
}

// SaveFile 保存文件记录
func (s *FileService) SaveFile(originalName, storedName, path, hash, mimeType string, size int64) (*model.File, error) {
	file := &model.File{
		OriginalName: originalName,
		StoredName:   storedName,
		Path:         path,
		Hash:         hash,
		Size:         size,
		MimeType:     mimeType,
	}

	savedFile, err := s.repo.Save(file)
	if err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	return savedFile, nil
}

// GetFile 查询单个文件记录
func (s *FileService) GetFile(id int64) (*model.File, error) {
	file, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	return file, nil
}

// ListFiles 查询文件列表
func (s *FileService) ListFiles(page, pageSize int32) ([]*model.File, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	files, total, err := s.repo.List(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list files: %w", err)
	}

	return files, total, nil
}
