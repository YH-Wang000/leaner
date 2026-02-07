package api_test

import (
	"bytes"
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

// 测试关注点：API参数校验功能
// 测试价值：
// 1. 验证请求参数的必填字段校验
// 2. 测试参数校验错误时的错误处理
// 3. 确保API能够正确拒绝无效参数
// 4. 验证query参数的边界情况处理
// 5. 提高API的健壮性和安全性

func TestParameterValidation(t *testing.T) {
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

	// 测试创建对话缺少title参数
	t.Run("Create conversation without title", func(t *testing.T) {
		// 创建测试请求
		jsonStr := []byte(`{}`)
		req, err := http.NewRequest(http.MethodPost, "/api/v1/conversations", bytes.NewBuffer(jsonStr))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "请求参数错误")
	})

	// 测试创建对话提供空title
	t.Run("Create conversation with empty title", func(t *testing.T) {
		// 创建测试请求
		jsonStr := []byte(`{"title": ""}`)
		req, err := http.NewRequest(http.MethodPost, "/api/v1/conversations", bytes.NewBuffer(jsonStr))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "请求参数错误")
	})

	// 测试发送消息缺少content参数
	t.Run("Send message without content", func(t *testing.T) {
		// 创建测试请求
		jsonStr := []byte(`{}`)
		req, err := http.NewRequest(http.MethodPost, "/api/v1/conversations/conv_001/messages", bytes.NewBuffer(jsonStr))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "请求参数错误")
	})

	// 测试发送消息提供空content
	t.Run("Send message with empty content", func(t *testing.T) {
		// 创建测试请求
		jsonStr := []byte(`{"content": ""}`)
		req, err := http.NewRequest(http.MethodPost, "/api/v1/conversations/conv_001/messages", bytes.NewBuffer(jsonStr))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "请求参数错误")
	})

	// 测试创建对话参数正确
	t.Run("Create conversation with valid title", func(t *testing.T) {
		// 创建测试请求
		jsonStr := []byte(`{"title": "新对话"}`)
		req, err := http.NewRequest(http.MethodPost, "/api/v1/conversations", bytes.NewBuffer(jsonStr))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "Test")
	})

	// 测试发送消息参数正确
	t.Run("Send message with valid content", func(t *testing.T) {
		// 创建测试请求
		jsonStr := []byte(`{"content": "你好"}`)
		req, err := http.NewRequest(http.MethodPost, "/api/v1/conversations/conv_001/messages", bytes.NewBuffer(jsonStr))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusOK, w.Code)
	})

	// 测试获取对话列表的query参数校验
	t.Run("Get conversations with negative page", func(t *testing.T) {
		// 创建测试请求
		req, err := http.NewRequest(http.MethodGet, "/api/v1/conversations?page=-1", nil)
		assert.NoError(t, err)

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Get conversations with negative limit", func(t *testing.T) {
		// 创建测试请求
		req, err := http.NewRequest(http.MethodGet, "/api/v1/conversations?limit=-10", nil)
		assert.NoError(t, err)

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Get conversations with limit exceeding maximum", func(t *testing.T) {
		// 创建测试请求
		req, err := http.NewRequest(http.MethodGet, "/api/v1/conversations?limit=200", nil)
		assert.NoError(t, err)

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusOK, w.Code)
	})

	// 测试获取消息列表的query参数校验
	t.Run("Get messages with negative limit", func(t *testing.T) {
		// 创建测试请求
		req, err := http.NewRequest(http.MethodGet, "/api/v1/conversations/conv_001/messages?limit=-10", nil)
		assert.NoError(t, err)

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Get messages with limit exceeding maximum", func(t *testing.T) {
		// 创建测试请求
		req, err := http.NewRequest(http.MethodGet, "/api/v1/conversations/conv_001/messages?limit=300", nil)
		assert.NoError(t, err)

		// 创建响应记录器
		w := httptest.NewRecorder()

		// 执行请求
		r.ServeHTTP(w, req)

		// 验证状态码
		assert.Equal(t, http.StatusOK, w.Code)
	})
}
