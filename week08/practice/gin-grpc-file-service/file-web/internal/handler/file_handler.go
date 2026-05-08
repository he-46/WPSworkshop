package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin-grpc-file-service/file-web/internal/service"
)

// FileHandler 文件 HTTP 处理器
type FileHandler struct {
	svc *service.FileService
}

// NewFileHandler 创建文件处理器
func NewFileHandler(svc *service.FileService) *FileHandler {
	return &FileHandler{
		svc: svc,
	}
}

// Uploads 批量上传文件
// POST /api/files/uploads
func (h *FileHandler) Uploads(c *gin.Context) {
	// 获取上传文件（支持多文件）
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No files provided",
		})
		return
	}

	files := form.File["file"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No files provided",
		})
		return
	}

	var results []map[string]interface{}

	for _, header := range files {
		file, err := header.Open()
		if err != nil {
			continue
		}

		result, err := h.svc.UploadFile(c.Request.Context(), file, header)
		file.Close()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		results = append(results, map[string]interface{}{
			"id":            result["id"],
			"original_name": result["original_name"],
			"stored_name":   result["stored_name"],
			"size":          result["size"],
			"mime_type":     result["mime_type"],
			"path":          result["path"],
		})
	}

	c.JSON(http.StatusOK, results)
}

// List 获取文件列表
// GET /api/files
func (h *FileHandler) List(c *gin.Context) {
	// 获取分页参数
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 调用 service 层查询
	files, err := h.svc.ListFiles(c.Request.Context(), int32(page), int32(pageSize))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 按要求的格式返回
	var result []map[string]interface{}
	for _, f := range files {
		result = append(result, map[string]interface{}{
			"id":            f["id"],
			"original_name": f["original_name"],
			"stored_name":   f["stored_name"],
			"size":          f["size"],
			"mime_type":     f["mime_type"],
			"path":          f["path"],
		})
	}

	c.JSON(http.StatusOK, result)
}

// Download 下载文件
// GET /api/files/download/:id
func (h *FileHandler) Download(c *gin.Context) {
	// 获取文件 ID
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file ID",
		})
		return
	}

	// 调用 gRPC 查询文件记录
	fileInfo, err := h.svc.GetFile(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "File not found",
		})
		return
	}

	// 获取文件路径
	storedName, ok := fileInfo["stored_name"].(string)
	if !ok || storedName == "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "File path not found",
		})
		return
	}

	filePath := h.svc.GetFilePath(storedName)

	// 返回文件内容
	originalName, _ := fileInfo["original_name"].(string)
	c.FileAttachment(filePath, originalName)
}
