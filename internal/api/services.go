package api

import (
	"leaner/internal/services"
)

// Services 包含所有API需要的服务实例
type Services struct {
	ConversationService services.ConversationService
	MessageService      services.MessageService
}

// NewServices 创建Services结构体实例
func NewServices(
	conversationService services.ConversationService,
	messageService services.MessageService,
) *Services {
	return &Services{
		ConversationService: conversationService,
		MessageService:      messageService,
	}
}
