package api_test

import (
	"context"

	"leaner/internal/models"

	"github.com/stretchr/testify/mock"
)

// MockConversationService 对话服务的mock实现（使用testify/mock）
type MockConversationService struct {
	mock.Mock
}

// GetConversations 获取对话列表
func (m *MockConversationService) GetConversations(ctx context.Context, page, limit int) ([]models.Conversation, int64, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]models.Conversation), args.Get(1).(int64), args.Error(2)
}

// CreateConversation 创建新对话
func (m *MockConversationService) CreateConversation(ctx context.Context, title string) (models.Conversation, error) {
	args := m.Called(ctx, title)
	return args.Get(0).(models.Conversation), args.Error(1)
}

// DeleteConversation 删除对话
func (m *MockConversationService) DeleteConversation(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockMessageService 消息服务的mock实现（使用testify/mock）
type MockMessageService struct {
	mock.Mock
}

// GetMessages 获取对话内历史消息列表
func (m *MockMessageService) GetMessages(ctx context.Context, conversationID string, limit int, before, after string) ([]models.Message, bool, error) {
	args := m.Called(ctx, conversationID, limit, before, after)
	return args.Get(0).([]models.Message), args.Get(1).(bool), args.Error(2)
}

// SendMessage 发送消息
func (m *MockMessageService) SendMessage(ctx context.Context, conversationID, content string, callback func(chunk string) error) (models.Message, error) {
	args := m.Called(ctx, conversationID, content, callback)
	return args.Get(0).(models.Message), args.Error(1)
}
