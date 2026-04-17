package handlers

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"ai-call/config"
	"ai-call/models"
	"ai-call/services"
	"ai-call/utils"
)

// AIHandler AI请求处理器
type AIHandler struct {
	metasoService *services.MetasoService
}

// NewAIHandler 创建新的AI处理器
func NewAIHandler(cfg *config.Config) *AIHandler {
	metasoService := services.NewMetasoService(cfg)
	return &AIHandler{
		metasoService: metasoService,
	}
}

// HandleAICall 处理AI调用请求
func (h *AIHandler) HandleAICall(c *gin.Context) {
	// 解析请求参数
	var req models.AIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendBadRequest(c, "请求参数解析失败: "+err.Error())
		return
	}

	// 验证参数
	if req.Message == "" {
		utils.SendBadRequest(c, "message参数不能为空")
		return
	}

	// 转换请求格式
	apiReq := h.metasoService.ConvertToAPIRequest(&req)

	// 调用秘塔API
	resp, err := h.metasoService.CallAI(apiReq)
	if err != nil {
		utils.SendBadGateway(c, "调用AI服务失败: "+err.Error())
		return
	}
	defer resp.Body.Close()

	// 处理流式响应
	if req.Stream == 1 {
		h.handleStreamResponse(c, resp)
		return
	}

	// 处理非流式响应
	h.handleNormalResponse(c, resp)
}

// handleNormalResponse 处理非流式响应
func (h *AIHandler) handleNormalResponse(c *gin.Context, resp *http.Response) {
	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		utils.SendInternalError(c, "读取API响应失败: "+err.Error())
		return
	}

	// 设置响应头
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// 返回原始响应
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}

// handleStreamResponse 处理流式响应
func (h *AIHandler) handleStreamResponse(c *gin.Context, resp *http.Response) {
	// 设置流式响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// 流式传输响应
	c.Stream(func(w io.Writer) bool {
		buffer := make([]byte, 1024)
		n, err := resp.Body.Read(buffer)
		if n > 0 {
			w.Write(buffer[:n])
			c.Writer.Flush()
		}
		if err != nil {
			return false
		}
		return true
	})
}
