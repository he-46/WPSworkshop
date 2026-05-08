package handler

import (
	"context"
	"encoding/json"
	"log"

	"google.golang.org/grpc/encoding"
	_ "google.golang.org/grpc/encoding/proto"

	pb "gin-grpc-file-service/file-service/gen/filepb"
	"gin-grpc-file-service/file-service/internal/model"
	"gin-grpc-file-service/file-service/internal/service"
)

// 注册 JSON codec
func init() {
	encoding.RegisterCodec(jsonCodec{})
}

type jsonCodec struct{}

func (jsonCodec) Marshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func (jsonCodec) Unmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

func (jsonCodec) Name() string {
	return "json"
}

// FileServiceHandler gRPC 文件服务处理器
type FileServiceHandler struct {
	pb.UnimplementedFileServiceServer
	svc *service.FileService
}

// NewFileServiceServer 创建文件服务处理器
func NewFileServiceServer(svc *service.FileService) *FileServiceHandler {
	return &FileServiceHandler{
		svc: svc,
	}
}

// modelToPB 将 model.File 转换为 pb.FileInfo
func modelToPB(file *model.File) *pb.FileInfo {
	if file == nil {
		return nil
	}
	return &pb.FileInfo{
		Id:           file.ID,
		OriginalName: file.OriginalName,
		StoredName:   file.StoredName,
		Path:         file.Path,
		Hash:         file.Hash,
		Size:         file.Size,
		MimeType:     file.MimeType,
		CreatedAt:    file.CreatedAt,
		UpdatedAt:    file.UpdatedAt,
	}
}

// SaveFile 保存文件记录
func (h *FileServiceHandler) SaveFile(ctx context.Context, req *pb.SaveFileRequest) (*pb.SaveFileResponse, error) {
	log.Printf("Received SaveFile request: original_name=%s, stored_name=%s, size=%d",
		req.GetOriginalName(), req.GetStoredName(), req.GetSize())

	file, err := h.svc.SaveFile(
		req.GetOriginalName(),
		req.GetStoredName(),
		req.GetPath(),
		req.GetHash(),
		req.GetMimeType(),
		req.GetSize(),
	)
	if err != nil {
		log.Printf("Failed to save file: %v", err)
		return nil, err
	}

	return &pb.SaveFileResponse{
		File: modelToPB(file),
	}, nil
}

// GetFile 查询单个文件记录
func (h *FileServiceHandler) GetFile(ctx context.Context, req *pb.GetFileRequest) (*pb.GetFileResponse, error) {
	log.Printf("Received GetFile request: id=%d", req.GetId())

	file, err := h.svc.GetFile(req.GetId())
	if err != nil {
		log.Printf("Failed to get file: %v", err)
		return nil, err
	}

	return &pb.GetFileResponse{
		File: modelToPB(file),
	}, nil
}

// ListFiles 查询文件列表
func (h *FileServiceHandler) ListFiles(ctx context.Context, req *pb.ListFilesRequest) (*pb.ListFilesResponse, error) {
	log.Printf("Received ListFiles request: page=%d, page_size=%d", req.GetPage(), req.GetPageSize())

	files, total, err := h.svc.ListFiles(req.GetPage(), req.GetPageSize())
	if err != nil {
		log.Printf("Failed to list files: %v", err)
		return nil, err
	}

	// 转换文件列表
	pbFiles := make([]*pb.FileInfo, 0, len(files))
	for _, f := range files {
		pbFiles = append(pbFiles, modelToPB(f))
	}

	return &pb.ListFilesResponse{
		Files: pbFiles,
		Total: total,
	}, nil
}
