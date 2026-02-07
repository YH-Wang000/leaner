package api_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"leaner/internal/api"
	"leaner/internal/models"
)

// 测试关注点：路由注册和基本HTTP方法访问
// 测试价值：
// 1. 验证所有API端点都能正确注册和访问
// 2. 确保各种HTTP方法（GET、POST、DELETE）都能正常处理
// 3. 验证基本的响应状态码
// 4. 作为API可用性的基本保障
//
// 注意：虽然参数校验测试也会间接测试路由注册，但本测试更专注于
// 所有端点的基本可访问性，确保API的整体结构正确

func TestRoutes(t *testing.T) {
	// 设置Gin模式
	gin.SetMode(gin.TestMode)

	// 创建Gin引擎
	r := gin.New()

	// 创建mock服务实例
	mockConversationService := &MockConversationService{}
	mockMessageService := &MockMessageService{}

	// 设置mock服务的行为
	// 对话服务
	mockConversationService.On("GetConversations", mock.Anything, mock.Anything, mock.Anything).
		Return([]models.Conversation{}, int64(0), nil)
	mockConversationService.On("CreateConversation", mock.Anything, mock.Anything).
		Return(models.Conversation{ID: "conv_001", Title: "Test", CreatedAt: time.Date(2026, 2, 6, 0, 0, 0, 0, time.UTC)}, nil)
	mockConversationService.On("DeleteConversation", mock.Anything, mock.Anything).
		Return(nil)

	// 消息服务
	mockMessageService.On("GetMessages", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return([]models.Message{}, false, nil)
	mockMessageService.On("SendMessage", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(models.Message{ID: "msg_001", ConversationID: "conv_001", Content: "Test", Role: "user", CreatedAt: time.Date(2026, 2, 6, 0, 0, 0, 0, time.UTC)}, nil)

	// 创建Services结构体实例
	services := api.NewServices(mockConversationService, mockMessageService)

	// 注册路由（注入mock服务）
	api.RegisterRoutes(r, services)

	// 测试用例
	testCases := []struct {
		name           string
		method         string
		path           string
		body           []byte
		expectedStatus int
	}{
		{
			name:           "Get conversations",
			method:         http.MethodGet,
			path:           "/api/v1/conversations",
			body:           nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Create conversation",
			method:         http.MethodPost,
			path:           "/api/v1/conversations",
			body:           []byte(`{"title": "测试对话"}`),
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Delete conversation",
			method:         http.MethodDelete,
			path:           "/api/v1/conversations/conv_001",
			body:           nil,
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "Get messages",
			method:         http.MethodGet,
			path:           "/api/v1/conversations/conv_001/messages",
			body:           nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Send message",
			method:         http.MethodPost,
			path:           "/api/v1/conversations/conv_001/messages",
			body:           []byte(`{"content": "测试消息"}`),
			expectedStatus: http.StatusOK,
		},
	}

	// 执行测试
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建测试请求
			var bodyReader io.Reader
			if tc.body != nil {
				bodyReader = bytes.NewBuffer(tc.body)
			}
			req, err := http.NewRequest(tc.method, tc.path, bodyReader)
			assert.NoError(t, err)

			// 如果有请求体，设置Content-Type
			if tc.body != nil {
				req.Header.Set("Content-Type", "application/json")
			}

			// 创建响应记录器
			w := httptest.NewRecorder()

			// 执行请求
			r.ServeHTTP(w, req)

			// 验证状态码
			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}
