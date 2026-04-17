package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"ai-call/config"
	"ai-call/models"
)

// MetasoService 秘塔API服务
type MetasoService struct {
	config *config.Config
}

// NewMetasoService 创建新的秘塔API服务
func NewMetasoService(cfg *config.Config) *MetasoService {
	return &MetasoService{
		config: cfg,
	}
}

// CallAI 调用秘塔AI API
func (s *MetasoService) CallAI(request *models.MetasoAPIRequest) (*http.Response, error) {
	// 构建请求体
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.config.MetasoAPIEndpoint, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.MetasoAPIKey)

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API调用失败: %v", err)
	}

	return resp, nil
}

// ConvertToAPIRequest 将客户端请求转换为API请求
func (s *MetasoService) ConvertToAPIRequest(clientReq *models.AIRequest) *models.MetasoAPIRequest {
	return &models.MetasoAPIRequest{
		Model:  "fast",                // 使用fast模型
		Stream: clientReq.Stream == 1, // 将0/1转换为布尔值
		Messages: []models.MetasoAPIMessage{
			{
				Role:    "user",
				Content: clientReq.Message,
			},
		},
	}
}
