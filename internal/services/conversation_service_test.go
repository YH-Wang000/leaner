package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"leaner/internal/models"
	"leaner/internal/repositories"
	"leaner/internal/services"
)

// MockConversationRepository 模拟对话仓库，实现ConversationRepository接口
type MockConversationRepository struct {
	mock.Mock
}

var _ repositories.ConversationRepository = &MockConversationRepository{}

// GetConversations 模拟获取对话列表
func (m *MockConversationRepository) GetConversations(ctx context.Context, page, limit int) ([]models.Conversation, int64, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]models.Conversation), args.Get(1).(int64), args.Error(2)
}

// CreateConversation 模拟创建对话
func (m *MockConversationRepository) CreateConversation(ctx context.Context, title string) (models.Conversation, error) {
	args := m.Called(ctx, title)
	return args.Get(0).(models.Conversation), args.Error(1)
}

// DeleteConversation 模拟删除对话
func (m *MockConversationRepository) DeleteConversation(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetConversationByID 模拟根据ID获取对话
func (m *MockConversationRepository) GetConversationByID(ctx context.Context, id string) (models.Conversation, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Conversation), args.Error(1)
}

// TestConversationService_GetConversations 测试GetConversations方法
func TestConversationService_GetConversations(t *testing.T) {
	testCases := []struct {
		name            string
		page            int
		limit           int
		expectedError   bool
		errorMessage    string
		mockConversations []models.Conversation
		mockTotal       int64
		mockError       error
	}{
		{
			name:            "正常情况：有效参数",
			page:            1,
			limit:           10,
			expectedError:   false,
			mockConversations: []models.Conversation{{ID: "conv_001", Title: "测试对话"}},
			mockTotal:       1,
			mockError:       nil,
		},
		{
			name:            "正常情况：边界参数",
			page:            0,
			limit:           0,
			expectedError:   false,
			mockConversations: []models.Conversation{},
			mockTotal:       0,
			mockError:       nil,
		},
		{
			name:            "错误情况：仓库返回错误",
			page:            1,
			limit:           10,
			expectedError:   true,
			errorMessage:    "模拟仓库错误",
			mockError:       errors.New("模拟仓库错误"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建mock仓库
			mockRepo := &MockConversationRepository{}

			// 设置mock行为
			if !tc.expectedError || tc.mockError != nil {
				mockRepo.On("GetConversations", mock.Anything, tc.page, tc.limit).
					Return(tc.mockConversations, tc.mockTotal, tc.mockError)
			}

			// 创建服务实例
			service := services.NewConversationService(mockRepo)

			// 调用方法
			conversations, total, err := service.GetConversations(context.Background(), tc.page, tc.limit)

			// 验证结果
			if tc.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorMessage)
				assert.Nil(t, conversations)
				assert.Zero(t, total)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.mockConversations, conversations)
				assert.Equal(t, tc.mockTotal, total)
				mockRepo.AssertCalled(t, "GetConversations", mock.Anything, tc.page, tc.limit)
			}
		})
	}
}

// TestConversationService_CreateConversation 测试CreateConversation方法
func TestConversationService_CreateConversation(t *testing.T) {
	testCases := []struct {
		name            string
		title           string
		expectedError   bool
		errorMessage    string
		mockConversation models.Conversation
		mockError       error
	}{
		{
			name:            "正常情况：有效标题",
			title:           "测试对话",
			expectedError:   false,
			mockConversation: models.Conversation{ID: "conv_001", Title: "测试对话"},
			mockError:       nil,
		},
		{
			name:            "正常情况：空标题",
			title:           "",
			expectedError:   false,
			mockConversation: models.Conversation{ID: "conv_001", Title: ""},
			mockError:       nil,
		},
		{
			name:            "错误情况：仓库返回错误",
			title:           "测试对话",
			expectedError:   true,
			errorMessage:    "模拟仓库错误",
			mockError:       errors.New("模拟仓库错误"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建mock仓库
			mockRepo := &MockConversationRepository{}

			// 设置mock行为
			if !tc.expectedError || tc.mockError != nil {
				mockRepo.On("CreateConversation", mock.Anything, tc.title).
					Return(tc.mockConversation, tc.mockError)
			}

			// 创建服务实例
			service := services.NewConversationService(mockRepo)

			// 调用方法
			conversation, err := service.CreateConversation(context.Background(), tc.title)

			// 验证结果
			if tc.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorMessage)
				assert.Equal(t, models.Conversation{}, conversation)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.mockConversation, conversation)
				mockRepo.AssertCalled(t, "CreateConversation", mock.Anything, tc.title)
			}
		})
	}
}

// TestConversationService_DeleteConversation 测试DeleteConversation方法
func TestConversationService_DeleteConversation(t *testing.T) {
	testCases := []struct {
		name            string
		id              string
		expectedError   bool
		errorMessage    string
		mockError       error
	}{
		{
			name:            "正常情况：有效ID",
			id:              "conv_001",
			expectedError:   false,
			mockError:       nil,
		},
		{
			name:            "正常情况：空ID",
			id:              "",
			expectedError:   false,
			mockError:       nil,
		},
		{
			name:            "错误情况：仓库返回错误",
			id:              "conv_001",
			expectedError:   true,
			errorMessage:    "模拟仓库错误",
			mockError:       errors.New("模拟仓库错误"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建mock仓库
			mockRepo := &MockConversationRepository{}

			// 设置mock行为
			if !tc.expectedError || tc.mockError != nil {
				mockRepo.On("DeleteConversation", mock.Anything, tc.id).
					Return(tc.mockError)
			}

			// 创建服务实例
			service := services.NewConversationService(mockRepo)

			// 调用方法
			err := service.DeleteConversation(context.Background(), tc.id)

			// 验证结果
			if tc.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.errorMessage)
			} else {
				assert.NoError(t, err)
				mockRepo.AssertCalled(t, "DeleteConversation", mock.Anything, tc.id)
			}
		})
	}
}
