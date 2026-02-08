package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"leaner/internal/models"
	"leaner/internal/rag"
	"leaner/internal/repositories"
	"leaner/internal/services"
)

// MockMessageRepository 模拟消息仓库，实现MessageRepository接口
type MockMessageRepository struct {
	mock.Mock
}

// MockModelService 模拟模型服务，实现ModelService接口
type MockModelService struct {
	mock.Mock
}

// GenerateResponse 模拟生成模型响应
func (m *MockModelService) GenerateResponse(ctx context.Context, messages []services.ModelMessage, callback func(chunk string) error) error {
	args := m.Called(ctx, messages, callback)
	return args.Error(0)
}

// MockRagService 模拟RAG服务，实现RagService接口
type MockRagService struct {
	mock.Mock
}

// RetrieveKnowledge 模拟检索知识
func (m *MockRagService) RetrieveKnowledge(ctx context.Context, query string, context []string, options rag.RetrieveOptions) ([]string, error) {
	args := m.Called(ctx, query, context, options)
	return args.Get(0).([]string), args.Error(1)
}

// UpdateKnowledge 模拟更新知识
func (m *MockRagService) UpdateKnowledge(ctx context.Context, content string) error {
	args := m.Called(ctx, content)
	return args.Error(0)
}

var _ repositories.MessageRepository = &MockMessageRepository{}

// GetMessages 模拟获取消息列表
func (m *MockMessageRepository) GetMessages(ctx context.Context, conversationID string, limit int, before, after string) ([]models.Message, bool, error) {
	args := m.Called(ctx, conversationID, limit, before, after)
	return args.Get(0).([]models.Message), args.Bool(1), args.Error(2)
}

// CreateMessage 模拟创建消息
func (m *MockMessageRepository) CreateMessage(ctx context.Context, message models.Message) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

// GetMessageByID 模拟根据ID获取消息
func (m *MockMessageRepository) GetMessageByID(ctx context.Context, id string) (models.Message, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Message), args.Error(1)
}

// DeleteMessagesByConversationID 模拟根据对话ID删除消息
func (m *MockMessageRepository) DeleteMessagesByConversationID(ctx context.Context, conversationID string) error {
	args := m.Called(ctx, conversationID)
	return args.Error(0)
}

// TestMessageService_GetMessages 测试GetMessages方法
func TestMessageService_GetMessages(t *testing.T) {
	testCases := []struct {
		name           string
		conversationID string
		limit          int
		before         string
		after          string
		expectedError  bool
		errorMessage   string
		mockMessages   []models.Message
		mockHasMore    bool
		mockError      error
		convExists     bool
	}{
		{
			name:           "正常情况：只有before",
			conversationID: "conv_001",
			limit:          50,
			before:         "2024-01-01T00:00:00Z",
			after:          "",
			expectedError:  false,
			mockMessages:   []models.Message{{ID: "msg_001", ConversationID: "conv_001"}},
			mockHasMore:    false,
			mockError:      nil,
			convExists:     true,
		},
		{
			name:           "正常情况：只有after",
			conversationID: "conv_001",
			limit:          50,
			before:         "",
			after:          "2024-01-01T00:00:00Z",
			expectedError:  false,
			mockMessages:   []models.Message{{ID: "msg_001", ConversationID: "conv_001"}},
			mockHasMore:    false,
			mockError:      nil,
			convExists:     true,
		},
		{
			name:           "正常情况：都没有",
			conversationID: "conv_001",
			limit:          50,
			before:         "",
			after:          "",
			expectedError:  false,
			mockMessages:   []models.Message{{ID: "msg_001", ConversationID: "conv_001"}},
			mockHasMore:    false,
			mockError:      nil,
			convExists:     true,
		},
		{
			name:           "错误情况：同时有before和after",
			conversationID: "conv_001",
			limit:          50,
			before:         "2024-01-01T00:00:00Z",
			after:          "2023-01-01T00:00:00Z",
			expectedError:  true,
			errorMessage:   "before和after参数不能同时存在",
			convExists:     true,
		},
		{
			name:           "错误情况：仓库返回错误",
			conversationID: "conv_001",
			limit:          50,
			before:         "",
			after:          "",
			expectedError:  true,
			errorMessage:   "模拟仓库错误",
			mockError:      errors.New("模拟仓库错误"),
			convExists:     true,
		},
		{
			name:           "错误情况：对话不存在",
			conversationID: "conv_999",
			limit:          50,
			before:         "",
			after:          "",
			expectedError:  true,
			errorMessage:   "conversation not found: conv_999",
			convExists:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建mock仓库
			mockMsgRepo := &MockMessageRepository{}
			mockConvRepo := &MockConversationRepository{}

			// 设置对话仓库mock行为
			if tc.convExists {
				mockConvRepo.On("GetConversationByID", mock.Anything, tc.conversationID).
					Return(models.Conversation{ID: tc.conversationID, Title: "Test Conversation"}, nil)
			} else {
				mockConvRepo.On("GetConversationByID", mock.Anything, tc.conversationID).
					Return(models.Conversation{}, errors.New("conversation not found: "+tc.conversationID))
			}

			// 设置消息仓库mock行为
			if !tc.expectedError || tc.mockError != nil {
				mockMsgRepo.On("GetMessages", mock.Anything, tc.conversationID, tc.limit, tc.before, tc.after).
					Return(tc.mockMessages, tc.mockHasMore, tc.mockError)
			}

			// 创建模拟模型服务
			mockModelService := &MockModelService{}

			// 创建模拟RAG服务
			mockRagService := &MockRagService{}

			// 创建服务实例
			service := services.NewMessageService(mockMsgRepo, mockConvRepo, mockModelService, mockRagService)

			// 调用方法
			messages, hasMore, err := service.GetMessages(context.Background(), tc.conversationID, tc.limit, tc.before, tc.after)

			// 验证结果
			if tc.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorMessage)
				assert.Nil(t, messages)
				assert.False(t, hasMore)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.mockMessages, messages)
				assert.Equal(t, tc.mockHasMore, hasMore)
				mockMsgRepo.AssertCalled(t, "GetMessages", mock.Anything, tc.conversationID, tc.limit, tc.before, tc.after)
			}

			// 验证对话仓库调用（只有在参数验证通过的情况下才会调用）
			if tc.before == "" || tc.after == "" {
				mockConvRepo.AssertCalled(t, "GetConversationByID", mock.Anything, tc.conversationID)
			}
		})
	}
}

// TestMessageService_SendMessage 测试SendMessage方法
func TestMessageService_SendMessage(t *testing.T) {
	testCases := []struct {
		name           string
		conversationID string
		content        string
		expectedError  bool
		errorMessage   string
		mockMessage    models.Message
		mockError      error
		convExists     bool
	}{
		{
			name:           "正常情况",
			conversationID: "conv_001",
			content:        "测试消息",
			expectedError:  false,
			mockMessage:    models.Message{ID: "msg_001", ConversationID: "conv_001", Content: "测试消息", Role: "user"},
			mockError:      nil,
			convExists:     true,
		},
		{
			name:           "错误情况：空conversationID",
			conversationID: "",
			content:        "测试消息",
			expectedError:  true,
			errorMessage:   "对话ID不能为空",
			convExists:     true,
		},
		{
			name:           "错误情况：空content",
			conversationID: "conv_001",
			content:        "",
			expectedError:  true,
			errorMessage:   "消息内容不能为空",
			convExists:     true,
		},
		{
			name:           "错误情况：仓库返回错误",
			conversationID: "conv_001",
			content:        "测试消息",
			expectedError:  true,
			errorMessage:   "模拟仓库错误",
			mockError:      errors.New("模拟仓库错误"),
			convExists:     true,
		},
		{
			name:           "错误情况：对话不存在",
			conversationID: "conv_999",
			content:        "测试消息",
			expectedError:  true,
			errorMessage:   "conversation not found: conv_999",
			convExists:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建mock仓库
			mockMsgRepo := &MockMessageRepository{}
			mockConvRepo := &MockConversationRepository{}

			// 设置对话仓库mock行为
			if tc.convExists && tc.conversationID != "" {
				mockConvRepo.On("GetConversationByID", mock.Anything, tc.conversationID).
					Return(models.Conversation{ID: tc.conversationID, Title: "Test Conversation"}, nil)
			} else if tc.conversationID != "" {
				mockConvRepo.On("GetConversationByID", mock.Anything, tc.conversationID).
					Return(models.Conversation{}, errors.New("conversation not found: "+tc.conversationID))
			}

			// 设置消息仓库mock行为
			if !tc.expectedError || tc.mockError != nil {
				mockMsgRepo.On("CreateMessage", mock.Anything, mock.AnythingOfType("models.Message")).
					Return(tc.mockError)
				mockMsgRepo.On("GetMessages", mock.Anything, tc.conversationID, 10, "", "").
					Return([]models.Message{}, false, nil)
			}

			// 创建模拟模型服务
			mockModelService := &MockModelService{}
			// 设置模型服务mock行为
			mockModelService.On("GenerateResponse", mock.Anything, mock.Anything, mock.Anything).
				Return(nil)

			// 创建模拟RAG服务
			mockRagService := &MockRagService{}
			// 设置RAG服务mock行为
			mockRagService.On("RetrieveKnowledge", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return([]string{}, nil)

			// 创建服务实例
			service := services.NewMessageService(mockMsgRepo, mockConvRepo, mockModelService, mockRagService)

			// 调用方法
			err := service.SendMessage(context.Background(), tc.conversationID, tc.content, func(chunk string) error {
				// 空回调函数，仅用于测试
				return nil
			})

			// 验证结果
			if tc.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorMessage)
			} else {
				assert.NoError(t, err)
				mockMsgRepo.AssertCalled(t, "CreateMessage", mock.Anything, mock.AnythingOfType("models.Message"))
			}

			// 验证对话仓库调用（如果conversationID不为空且content不为空）
			if tc.conversationID != "" && tc.content != "" {
				mockConvRepo.AssertCalled(t, "GetConversationByID", mock.Anything, tc.conversationID)
			}
		})
	}
}
