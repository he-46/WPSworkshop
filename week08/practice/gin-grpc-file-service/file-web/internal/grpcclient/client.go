package grpcclient

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding"
	_ "google.golang.org/grpc/encoding/proto"

	pb "gin-grpc-file-service/file-web/gen/filepb"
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

// FileServiceClient gRPC 文件服务客户端
type FileServiceClient struct {
	client pb.FileServiceClient
	conn   *grpc.ClientConn
}

// NewFileServiceClient 创建 gRPC 客户端
func NewFileServiceClient(serverAddr string) (*FileServiceClient, error) {
	// 建立连接
	conn, err := grpc.Dial(
		serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(5*time.Second),
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype("json")),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to file service: %w", err)
	}

	client := pb.NewFileServiceClient(conn)
	log.Printf("Connected to file service at %s", serverAddr)

	return &FileServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

// SaveFile 保存文件记录
func (c *FileServiceClient) SaveFile(ctx context.Context, originalName, storedName, path, hash, mimeType string, size int64) (*pb.FileInfo, error) {
	req := &pb.SaveFileRequest{
		OriginalName: originalName,
		StoredName:   storedName,
		Path:         path,
		Hash:         hash,
		Size:         size,
		MimeType:     mimeType,
	}

	resp, err := c.client.SaveFile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to save file via gRPC: %w", err)
	}

	return resp.GetFile(), nil
}

// GetFile 查询单个文件记录
func (c *FileServiceClient) GetFile(ctx context.Context, id int64) (*pb.FileInfo, error) {
	req := &pb.GetFileRequest{
		Id: id,
	}

	resp, err := c.client.GetFile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get file via gRPC: %w", err)
	}

	return resp.GetFile(), nil
}

// ListFiles 查询文件列表
func (c *FileServiceClient) ListFiles(ctx context.Context, page, pageSize int32) (*pb.ListFilesResponse, error) {
	req := &pb.ListFilesRequest{
		Page:     page,
		PageSize: pageSize,
	}

	resp, err := c.client.ListFiles(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list files via gRPC: %w", err)
	}

	return resp, nil
}

// Close 关闭连接
func (c *FileServiceClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
