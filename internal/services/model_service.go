package services

import (
	"context"
)

// ModelMessage 模型消息结构体
type ModelMessage struct {
	Role    string `json:"role"`    // 角色：user 或 assistant
	Content string `json:"content"` // 消息内容
}

// ModelService 模型服务接口
type ModelService interface {
	// GenerateResponse 生成模型响应
	// ctx: 上下文
	// messages: 消息列表，包含历史消息
	// callback: 流式回调函数，用于处理实时响应
	// 返回值: 错误
	GenerateResponse(ctx context.Context, messages []ModelMessage, callback func(chunk string) error) error
}
