package models

// AIRequest 客户端请求结构
type AIRequest struct {
	Message string `json:"message" binding:"required"`
	Stream  int    `json:"stream" binding:"omitempty,oneof=0 1"`
}

// MetasoAPIRequest 发送到秘塔API的请求结构
type MetasoAPIRequest struct {
	Model    string             `json:"model"`
	Stream   bool               `json:"stream"`
	Messages []MetasoAPIMessage `json:"messages"`
}

// MetasoAPIMessage 消息结构
type MetasoAPIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
