package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"leaner/internal/models"
	"leaner/internal/repositories"
)

// MessageService 消息服务接口
type MessageService interface {
	// GetMessages 获取对话内历史消息列表
	// ctx: 上下文
	// conversationID: 对话ID
	// limit: 返回消息数量
	// before: 获取此时间戳之前的消息
	// after: 获取此时间戳之后的消息
	// 返回值: 消息列表, 是否有更多, 错误
	GetMessages(ctx context.Context, conversationID string, limit int, before, after string) ([]models.Message, bool, error)

	// SendMessage 发送消息
	// ctx: 上下文
	// conversationID: 对话ID
	// content: 消息内容
	// callback: 流式回调函数，用于处理实时响应
	// 返回值: 消息, 错误
	SendMessage(ctx context.Context, conversationID, content string, callback func(chunk string) error) (models.Message, error)
}

// messageService 消息服务实现
type messageService struct {
	repo         repositories.MessageRepository
	convRepo     repositories.ConversationRepository
	modelService ModelService
}

// NewMessageService 创建消息服务实例
func NewMessageService(repo repositories.MessageRepository, convRepo repositories.ConversationRepository, modelService ModelService) MessageService {
	return &messageService{repo: repo, convRepo: convRepo, modelService: modelService}
}

// GetMessages 获取对话内历史消息列表
func (s *messageService) GetMessages(ctx context.Context, conversationID string, limit int, before, after string) ([]models.Message, bool, error) {
	// 校验参数：before和after不能同时存在
	if before != "" && after != "" {
		return nil, false, errors.New("before和after参数不能同时存在")
	}

	// 校验对话是否存在
	_, err := s.convRepo.GetConversationByID(ctx, conversationID)
	if err != nil {
		return nil, false, err
	}

	return s.repo.GetMessages(ctx, conversationID, limit, before, after)
}

// SendMessage 发送消息
func (s *messageService) SendMessage(ctx context.Context, conversationID, content string, callback func(chunk string) error) (models.Message, error) {
	if conversationID == "" {
		return models.Message{}, errors.New("对话ID不能为空")
	}
	if content == "" {
		return models.Message{}, errors.New("消息内容不能为空")
	}

	// 校验对话是否存在
	_, err := s.convRepo.GetConversationByID(ctx, conversationID)
	if err != nil {
		return models.Message{}, err
	}

	// 创建消息对象
	message := models.Message{
		ConversationID: conversationID,
		Role:           "user",
		Content:        content,
	}

	// 保存用户消息
	savedMessage, err := s.repo.CreateMessage(ctx, message)
	if err != nil {
		return models.Message{}, err
	}

	// 构建消息列表
	messages := []ModelMessage{}

	// 获取对话的历史消息
	historyMessages, _, err := s.repo.GetMessages(ctx, conversationID, 10, "", "")
	if err != nil {
		return models.Message{}, err
	}

	// 添加历史消息到消息列表
	for _, msg := range historyMessages {
		messages = append(messages, ModelMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// 添加当前消息到消息列表
	messages = append(messages, ModelMessage{
		Role:    "user",
		Content: content,
	})

	// 创建响应内容缓冲区
	var responseBuilder strings.Builder

	// 创建装饰器回调函数，用于累积响应内容并发送给原始回调
	decoratedCallback := func(chunk string) error {
		// 累积响应内容
		responseBuilder.WriteString(chunk)
		// 调用原始回调函数，发送流式响应
		return callback(chunk)
	}

	// 使用模型服务生成响应
	if s.modelService != nil {
		if err := s.modelService.GenerateResponse(ctx, messages, decoratedCallback); err != nil {
			return models.Message{}, err
		}
	} else {
		// 如果没有模型服务，使用默认的模拟响应
		responseChunks := []string{"Hello ", "world", "! How can I ", "help you today?"}
		for _, chunk := range responseChunks {
			if err := decoratedCallback(chunk); err != nil {
				return models.Message{}, err
			}
			// 模拟网络延迟
			time.Sleep(100 * time.Millisecond)
		}
	}

	// 将模型响应保存到数据库
	responseContent := responseBuilder.String()
	if responseContent != "" {
		assistantMessage := models.Message{
			ConversationID: conversationID,
			Role:           "assistant",
			Content:        responseContent,
		}
		_, err = s.repo.CreateMessage(ctx, assistantMessage)
		if err != nil {
			return models.Message{}, err
		}
	}

	return savedMessage, nil
}
