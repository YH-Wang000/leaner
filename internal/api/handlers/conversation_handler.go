package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"leaner/internal/api/middleware"
	"leaner/internal/api/types"
	"leaner/internal/services"
)

// ConversationHandler 对话处理器
type ConversationHandler struct {
	service services.ConversationService
}

// NewConversationHandler 创建对话处理器实例
func NewConversationHandler(service services.ConversationService) *ConversationHandler {
	return &ConversationHandler{
		service: service,
	}
}

// GetConversations 获取对话列表
// @Summary 获取对话列表
// @Description 获取用户的所有对话列表，每个对话包含最近的消息
// @Tags conversations
// @Accept json
// @Produce json
// @Param page query int false "页码"
// @Param limit query int false "每页数量"
// @Success 200 {object} types.ConversationListResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /api/v1/conversations [get]
func (h *ConversationHandler) GetConversations(c *gin.Context) {
	// 获取带traceID的logger
	log := middleware.GetLogger(c)
	log.Info("Processing GetConversations request")

	// 解析并验证查询参数
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	// 调用服务层获取对话列表
	conversations, total, err := h.service.GetConversations(c.Request.Context(), page, limit)
	if err != nil {
		log.Error("Failed to get conversations", "error", err)
		c.JSON(http.StatusInternalServerError, types.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "获取对话列表失败",
		})
		return
	}

	// 转换为API响应格式
	apiConversations := make([]types.Conversation, len(conversations))
	for i, conv := range conversations {
		apiConversations[i] = types.Conversation{
			ID:        conv.ID,
			Title:     conv.Title,
			CreatedAt: conv.CreatedAt.Format(time.RFC3339),
		}
	}

	// 构建响应
	response := types.ConversationListResponse{
		Total:         total,
		Page:          page,
		Limit:         limit,
		Conversations: apiConversations,
	}

	// 返回结果
	c.JSON(http.StatusOK, response)
}

// CreateConversation 创建新对话
// @Summary 创建新对话
// @Description 创建一个新的对话
// @Tags conversations
// @Accept json
// @Produce json
// @Param request body types.CreateConversationRequest true "对话创建请求"
// @Success 201 {object} types.Conversation
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /api/v1/conversations [post]
func (h *ConversationHandler) CreateConversation(c *gin.Context) {
	// 获取带traceID的logger
	log := middleware.GetLogger(c)
	log.Info("Processing CreateConversation request")

	// 解析请求体并验证参数
	var req types.CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid request parameters", "error", err)
		c.JSON(http.StatusBadRequest, types.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 调用服务层创建对话
	conversation, err := h.service.CreateConversation(c.Request.Context(), req.Title)
	if err != nil {
		log.Error("Failed to create conversation", "error", err)
		c.JSON(http.StatusInternalServerError, types.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "创建对话失败",
		})
		return
	}

	// 转换为API响应格式
	apiConversation := types.Conversation{
		ID:        conversation.ID,
		Title:     conversation.Title,
		CreatedAt: conversation.CreatedAt.Format(time.RFC3339),
	}

	// 返回结果
	c.JSON(http.StatusCreated, apiConversation)
}

// DeleteConversation 删除对话
// @Summary 删除对话
// @Description 删除指定的对话及其所有消息
// @Tags conversations
// @Accept json
// @Produce json
// @Param conversationId path string true "对话ID"
// @Success 204 {object} nil
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /api/v1/conversations/{conversationId} [delete]
func (h *ConversationHandler) DeleteConversation(c *gin.Context) {
	// 获取带traceID的logger
	log := middleware.GetLogger(c)
	conversationID := c.Param("conversationId")
	log.Info("Processing DeleteConversation request", "conversationId", conversationID)

	// 调用服务层删除对话
	err := h.service.DeleteConversation(c.Request.Context(), conversationID)
	if err != nil {
		log.Error("Failed to delete conversation", "error", err, "conversationId", conversationID)
		c.JSON(http.StatusInternalServerError, types.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "删除对话失败",
		})
		return
	}

	// 返回结果
	c.Status(http.StatusNoContent)
}
