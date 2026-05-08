package repository

import (
	"fmt"

	"gin-grpc-file-service/file-service/internal/database"
	"gin-grpc-file-service/file-service/internal/model"
)

// FileRepository 文件仓库
type FileRepository struct{}

// NewFileRepository 创建文件仓库
func NewFileRepository() *FileRepository {
	return &FileRepository{}
}

// Save 保存文件记录
func (r *FileRepository) Save(file *model.File) (*model.File, error) {
	result, err := database.DB.Exec(
		"INSERT INTO files (original_name, stored_name, path, hash, size, mime_type) VALUES (?, ?, ?, ?, ?, ?)",
		file.OriginalName, file.StoredName, file.Path, file.Hash, file.Size, file.MimeType,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save file record: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	file.ID = id

	// 查询完整记录（包含 created_at, updated_at）
	row := database.DB.QueryRow("SELECT id, original_name, stored_name, path, hash, size, mime_type, created_at, updated_at FROM files WHERE id = ?", id)
	err = row.Scan(&file.ID, &file.OriginalName, &file.StoredName, &file.Path, &file.Hash, &file.Size, &file.MimeType, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to query saved file: %w", err)
	}

	return file, nil
}

// GetByID 根据 ID 查询文件记录
func (r *FileRepository) GetByID(id int64) (*model.File, error) {
	file := &model.File{}
	row := database.DB.QueryRow("SELECT id, original_name, stored_name, path, hash, size, mime_type, created_at, updated_at FROM files WHERE id = ?", id)
	err := row.Scan(&file.ID, &file.OriginalName, &file.StoredName, &file.Path, &file.Hash, &file.Size, &file.MimeType, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}
	return file, nil
}

// List 查询文件列表
func (r *FileRepository) List(page, pageSize int32) ([]*model.File, int32, error) {
	// 查询总数
	var total int32
	err := database.DB.QueryRow("SELECT COUNT(*) FROM files").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count files: %w", err)
	}

	// 查询分页数据
	offset := (page - 1) * pageSize
	rows, err := database.DB.Query(
		"SELECT id, original_name, stored_name, path, hash, size, mime_type, created_at, updated_at FROM files ORDER BY id DESC LIMIT ? OFFSET ?",
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []*model.File
	for rows.Next() {
		file := &model.File{}
		err := rows.Scan(&file.ID, &file.OriginalName, &file.StoredName, &file.Path, &file.Hash, &file.Size, &file.MimeType, &file.CreatedAt, &file.UpdatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan file row: %w", err)
		}
		files = append(files, file)
	}

	return files, total, nil
}
