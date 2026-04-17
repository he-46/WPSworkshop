package utils

import "github.com/gin-gonic/gin"

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

// SendError 发送错误响应
func SendError(c *gin.Context, code int, message string) {
	c.JSON(code, ErrorResponse{
		Error: message,
		Code:  code,
	})
}

// SendBadRequest 发送400错误
func SendBadRequest(c *gin.Context, message string) {
	SendError(c, 400, message)
}

// SendInternalError 发送500错误
func SendInternalError(c *gin.Context, message string) {
	SendError(c, 500, message)
}

// SendBadGateway 发送502错误
func SendBadGateway(c *gin.Context, message string) {
	SendError(c, 502, message)
}
