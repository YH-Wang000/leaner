package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"leaner/internal/models"
	"leaner/internal/repositories"
)

// conversationRepository GORM对话仓库实现
type conversationRepository struct {
	db *gorm.DB
}

// NewConversationRepository 创建对话仓库实例
func NewConversationRepository(db *gorm.DB) repositories.ConversationRepository {
	return &conversationRepository{db: db}
}

// GetConversations 获取对话列表
func (r *conversationRepository) GetConversations(ctx context.Context, page, limit int) ([]models.Conversation, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	var conversations []models.Conversation
	var total int64

	// 查询总数量
	if err := r.db.WithContext(ctx).Model(&models.Conversation{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count conversations: %w", err)
	}

	// 查询对话列表
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&conversations).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to query conversations: %w", err)
	}

	return conversations, total, nil
}

// CreateConversation 创建新对话
func (r *conversationRepository) CreateConversation(ctx context.Context, title string) (models.Conversation, error) {
	conversation := models.Conversation{
		ID:    fmt.Sprintf("conv_%d", time.Now().UnixNano()/1000000),
		Title: title,
	}

	if err := r.db.WithContext(ctx).Create(&conversation).Error; err != nil {
		return models.Conversation{}, fmt.Errorf("failed to create conversation: %w", err)
	}

	return conversation, nil
}

// DeleteConversation 删除对话
func (r *conversationRepository) DeleteConversation(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&models.Conversation{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete conversation: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("conversation not found: %s", id)
	}

	return nil
}

// GetConversationByID 根据ID获取对话
func (r *conversationRepository) GetConversationByID(ctx context.Context, id string) (models.Conversation, error) {
	var conversation models.Conversation

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&conversation).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return models.Conversation{}, fmt.Errorf("conversation not found: %s", id)
		}
		return models.Conversation{}, fmt.Errorf("failed to get conversation: %w", err)
	}

	return conversation, nil
}
