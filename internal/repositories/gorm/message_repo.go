package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"leaner/internal/models"
	"leaner/internal/repositories"
)

// messageRepository GORM消息仓库实现
type messageRepository struct {
	db *gorm.DB
}

// NewMessageRepository 创建消息仓库实例
func NewMessageRepository(db *gorm.DB) repositories.MessageRepository {
	return &messageRepository{db: db}
}

// GetMessages 获取对话内历史消息列表
func (r *messageRepository) GetMessages(ctx context.Context, conversationID string, limit int, before, after string) ([]models.Message, bool, error) {
	if limit < 1 {
		limit = 20
	}

	// 校验参数：before和after不能同时存在
	if before != "" && after != "" {
		return nil, false, fmt.Errorf("before and after parameters cannot exist simultaneously")
	}

	var messages []models.Message

	query := r.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID)

	// 添加时间过滤条件
	if before != "" {
		query = query.Where("created_at < ?", before)
	}

	if after != "" {
		query = query.Where("created_at > ?", after)
	}

	// 查询消息列表（多查询一条用于判断是否有更多）
	if err := query.
		Order("created_at DESC").
		Limit(limit + 1).
		Find(&messages).Error; err != nil {
		return nil, false, fmt.Errorf("failed to query messages: %w", err)
	}

	// 检查是否有更多消息
	hasMore := false
	if len(messages) > limit {
		hasMore = true
		messages = messages[:limit]
	}

	return messages, hasMore, nil
}

// CreateMessage 创建消息
func (r *messageRepository) CreateMessage(ctx context.Context, message models.Message) (models.Message, error) {
	// 如果没有ID，生成一个
	if message.ID == "" {
		message.ID = fmt.Sprintf("msg_%d", time.Now().UnixNano()/1000000)
	}

	if err := r.db.WithContext(ctx).Create(&message).Error; err != nil {
		return models.Message{}, fmt.Errorf("failed to create message: %w", err)
	}

	return message, nil
}

// GetMessageByID 根据ID获取消息
func (r *messageRepository) GetMessageByID(ctx context.Context, id string) (models.Message, error) {
	var message models.Message

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&message).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return models.Message{}, fmt.Errorf("message not found: %s", id)
		}
		return models.Message{}, fmt.Errorf("failed to get message: %w", err)
	}

	return message, nil
}

// DeleteMessagesByConversationID 根据对话ID删除所有消息
func (r *messageRepository) DeleteMessagesByConversationID(ctx context.Context, conversationID string) error {
	if conversationID == "" {
		return fmt.Errorf("conversation ID cannot be empty")
	}

	if err := r.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Delete(&models.Message{}).Error; err != nil {
		return fmt.Errorf("failed to delete messages: %w", err)
	}

	return nil
}
