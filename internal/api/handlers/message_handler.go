package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"leaner/internal/api/middleware"
	"leaner/internal/api/types"
	"leaner/internal/services"
)

// MessageHandler 消息处理器
type MessageHandler struct {
	service services.MessageService
}

// NewMessageHandler 创建消息处理器实例
func NewMessageHandler(service services.MessageService) *MessageHandler {
	return &MessageHandler{
		service: service,
	}
}

// GetMessages 获取对话内历史消息列表
// @Summary 获取对话内历史消息列表
// @Description 根据对话ID获取该对话的历史消息，默认返回最新的消息
// @Tags messages
// @Accept json
// @Produce json
// @Param conversationId path string true "对话ID"
// @Param limit query int false "返回消息数量"
// @Param before query string false "获取此时间戳之前的消息"
// @Param after query string false "获取此时间戳之后的消息"
// @Success 200 {object} types.MessageListResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /api/v1/conversations/{conversationId}/messages [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	// 获取带traceID的logger
	log := middleware.GetLogger(c)
	conversationID := c.Param("conversationId")
	log.Info("Processing GetMessages request", "conversationId", conversationID)

	// 解析并验证查询参数
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit < 1 || limit > 200 {
		limit = 50
	}
	before := c.Query("before")
	after := c.Query("after")

	// 调用服务层获取消息列表
	messages, hasMore, err := h.service.GetMessages(c.Request.Context(), conversationID, limit, before, after)
	if err != nil {
		log.Error("Failed to get messages", "error", err, "conversationId", conversationID)
		c.JSON(http.StatusInternalServerError, types.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "获取消息列表失败",
		})
		return
	}

	// 转换为API响应格式
	apiMessages := make([]types.Message, len(messages))
	for i, msg := range messages {
		apiMessages[i] = types.Message{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			Role:           msg.Role,
			Content:        msg.Content,
			CreatedAt:      msg.CreatedAt.Format(time.RFC3339),
		}
	}

	// 构建响应
	response := types.MessageListResponse{
		Messages: apiMessages,
		HasMore:  hasMore,
	}

	// 返回结果
	c.JSON(http.StatusOK, response)
}

// SendMessage 在对话内发送消息
// @Summary 在对话内发送消息
// @Description 向指定对话发送消息，并通过流式响应获取AI的回复
// @Tags messages
// @Accept json
// @Produce text/event-stream
// @Param conversationId path string true "对话ID"
// @Param request body types.MessageRequest true "消息发送请求"
// @Success 200 {object} types.StreamResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /api/v1/conversations/{conversationId}/messages [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	// 获取带traceID的logger
	log := middleware.GetLogger(c)
	conversationID := c.Param("conversationId")
	log.Info("Processing SendMessage request", "conversationId", conversationID)

	// 解析请求体并验证参数
	var req types.MessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("Invalid request parameters", "error", err)
		c.JSON(http.StatusBadRequest, types.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	// 生成消息ID
	messageID := fmt.Sprintf("msg_%d", time.Now().UnixNano()/1000000)
	createdAt := time.Now().Unix()

	// 创建回调函数，用于处理流式响应
	var chunkIndex int
	callback := func(chunk string) error {
		// 创建流式响应
		streamResponse := types.StreamResponse{
			ID:      messageID,
			Object:  "chat.completion.chunk",
			Created: createdAt,
			Model:   "gpt-3.5-turbo",
			Choices: []types.Choice{
				{
					Index: chunkIndex,
					Delta: types.Delta{
						Role:    "assistant",
						Content: chunk,
					},
					FinishReason: "",
				},
			},
		}

		// 发送SSE格式的响应
		responseJSON, err := json.Marshal(streamResponse)
		if err != nil {
			return err
		}

		if _, err := fmt.Fprintf(c.Writer, "data: %s\n\n", string(responseJSON)); err != nil {
			return err
		}

		// 刷新响应，确保数据立即发送到前端
		c.Writer.Flush()
		chunkIndex++
		return nil
	}

	// 调用服务层发送消息
	_, err := h.service.SendMessage(c.Request.Context(), conversationID, req.Content, callback)
	if err != nil {
		log.Error("Failed to send message", "error", err, "conversationId", conversationID)
		// 发送错误信息
		errorResponse := types.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "发送消息失败: " + err.Error(),
		}
		errorJSON, _ := json.Marshal(errorResponse)
		if _, err := fmt.Fprintf(c.Writer, "error: %s\n\n", string(errorJSON)); err != nil {
			log.Error("Failed to send error message", "error", err)
		}
		c.Writer.Flush()
		return
	}

	// 发送完成信号
	finishResponse := types.StreamResponse{
		ID:      messageID,
		Object:  "chat.completion.chunk",
		Created: createdAt,
		Model:   "gpt-3.5-turbo",
		Choices: []types.Choice{
			{
				Index:        chunkIndex,
				Delta:        types.Delta{},
				FinishReason: "stop",
			},
		},
	}
	finishJSON, _ := json.Marshal(finishResponse)
	if _, err := fmt.Fprintf(c.Writer, "data: %s\n\n", string(finishJSON)); err != nil {
		log.Error("Failed to send finish message", "error", err)
	}
	c.Writer.Flush()
}
