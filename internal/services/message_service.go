package services

import (
	"context"
	"errors"
	"strings"

	"leaner/internal/models"
	"leaner/internal/rag"
	"leaner/internal/repositories"
)

const (
	MsgRoleUser      = "user"
	MsgRoleAssistant = "assistant"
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
	SendMessage(ctx context.Context, conversationID, content string, callback func(chunk string) error) error
}

// messageService 消息服务实现
type messageService struct {
	repo         repositories.MessageRepository
	convRepo     repositories.ConversationRepository
	modelService ModelService
	ragService   rag.RagService
}

// NewMessageService 创建消息服务实例
func NewMessageService(repo repositories.MessageRepository, convRepo repositories.ConversationRepository, modelService ModelService, ragService rag.RagService) MessageService {
	return &messageService{repo: repo, convRepo: convRepo, modelService: modelService, ragService: ragService}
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
func (s *messageService) SendMessage(ctx context.Context, conversationID, content string, callback func(chunk string) error) error {
	if conversationID == "" {
		return errors.New("对话ID不能为空")
	}
	if content == "" {
		return errors.New("消息内容不能为空")
	}

	// 校验对话是否存在
	if _, err := s.convRepo.GetConversationByID(ctx, conversationID); err != nil {
		return err
	}

	// 创建消息对象
	message := models.Message{
		ConversationID: conversationID,
		Role:           MsgRoleUser,
		Content:        content,
	}

	// 保存用户消息
	if err := s.repo.CreateMessage(ctx, message); err != nil {
		return err
	}

	// 获取对话的历史消息
	historyMessages, _, err := s.repo.GetMessages(ctx, conversationID, 10, "", "")
	if err != nil {
		return err
	}

	// 构建消息列表
	var messages []ModelMessage

	// 添加历史消息到消息列表
	for _, msg := range historyMessages {
		messages = append(messages, ModelMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// 处理知识检索和添加
	s.processKnowledgeRetrieval(ctx, content, historyMessages, &messages)

	// 添加当前消息到消息列表
	messages = append(messages, ModelMessage{
		Role:    MsgRoleUser,
		Content: content,
	})

	// 创建响应内容缓冲区
	var responseBuilder strings.Builder

	// 创建装饰器回调函数
	decoratedCallback := s.createDecoratedCallback(&responseBuilder, callback)

	// 使用模型服务生成响应
	if err := s.modelService.GenerateResponse(ctx, messages, decoratedCallback); err != nil {
		return err
	}

	// 将模型响应保存到数据库
	return s.saveAssistantMessage(ctx, conversationID, responseBuilder.String())
}

// processKnowledgeRetrieval 处理知识检索和添加
func (s *messageService) processKnowledgeRetrieval(ctx context.Context, content string, historyMessages []models.Message, messages *[]ModelMessage) {
	// 构建上下文用于知识检索
	context := s.buildRetrievalContext(historyMessages)

	// 检索相关知识
	knowledge := s.retrieveKnowledge(ctx, content, context)

	// 如果有检索到的知识，添加到消息列表
	if len(knowledge) > 0 {
		s.addKnowledgeToMessages(knowledge, messages)
	}
}

// buildRetrievalContext 构建用于知识检索的上下文
func (s *messageService) buildRetrievalContext(historyMessages []models.Message) []string {
	var context []string
	for _, msg := range historyMessages {
		context = append(context, msg.Role+": "+msg.Content)
	}
	return context
}

// retrieveKnowledge 检索相关知识
func (s *messageService) retrieveKnowledge(ctx context.Context, content string, context []string) []string {
	if s.ragService == nil {
		return []string{}
	}

	options := rag.RetrieveOptions{
		TopK:      3,
		Threshold: 0.7,
		Freshness: true,
	}

	knowledge, err := s.ragService.RetrieveKnowledge(ctx, content, context, options)
	if err != nil {
		// 记录错误但不中断流程
		// TODO: 添加日志记录
		return []string{}
	}

	return knowledge
}

// addKnowledgeToMessages 将知识添加到消息列表
func (s *messageService) addKnowledgeToMessages(knowledge []string, messages *[]ModelMessage) {
	knowledgeContent := "相关知识: "
	for _, k := range knowledge {
		knowledgeContent += "\n- " + k
	}

	*messages = append(*messages, ModelMessage{
		Role:    "system",
		Content: knowledgeContent,
	})
}

// createDecoratedCallback 创建装饰器回调函数
func (s *messageService) createDecoratedCallback(responseBuilder *strings.Builder, originalCallback func(chunk string) error) func(chunk string) error {
	return func(chunk string) error {
		// 累积响应内容
		responseBuilder.WriteString(chunk)
		// 调用原始回调函数，发送流式响应
		return originalCallback(chunk)
	}
}

// saveAssistantMessage 保存助手消息
func (s *messageService) saveAssistantMessage(ctx context.Context, conversationID string, content string) error {
	if content == "" {
		return nil
	}

	assistantMessage := models.Message{
		ConversationID: conversationID,
		Role:           MsgRoleAssistant,
		Content:        content,
	}

	return s.repo.CreateMessage(ctx, assistantMessage)
}
