package services

import (
	"context"

	"leaner/internal/models"
	"leaner/internal/repositories"
)

// ConversationService 对话服务接口
type ConversationService interface {
	// GetConversations 获取对话列表
	// ctx: 上下文
	// page: 页码
	// limit: 每页数量
	// 返回值: 对话列表, 总数量, 错误
	GetConversations(ctx context.Context, page, limit int) ([]models.Conversation, int64, error)

	// CreateConversation 创建新对话
	// ctx: 上下文
	// title: 对话标题
	// 返回值: 对话, 错误
	CreateConversation(ctx context.Context, title string) (models.Conversation, error)

	// DeleteConversation 删除对话
	// ctx: 上下文
	// id: 对话ID
	// 返回值: 错误
	DeleteConversation(ctx context.Context, id string) error
}

// conversationService 对话服务实现
type conversationService struct {
	repo repositories.ConversationRepository
}

// NewConversationService 创建对话服务实例
func NewConversationService(repo repositories.ConversationRepository) ConversationService {
	return &conversationService{repo: repo}
}

// GetConversations 获取对话列表
func (s *conversationService) GetConversations(ctx context.Context, page, limit int) ([]models.Conversation, int64, error) {
	return s.repo.GetConversations(ctx, page, limit)
}

// CreateConversation 创建新对话
func (s *conversationService) CreateConversation(ctx context.Context, title string) (models.Conversation, error) {
	return s.repo.CreateConversation(ctx, title)
}

// DeleteConversation 删除对话
func (s *conversationService) DeleteConversation(ctx context.Context, id string) error {
	return s.repo.DeleteConversation(ctx, id)
}
