package gorm

import (
	"context"
	"errors"
	"time"

	"leaner/internal/models"

	"gorm.io/gorm"
)

// CursorStore 基于GORM的分析游标存储实现
type CursorStore struct {
	db *gorm.DB
}

// NewGormCursorStore 创建基于GORM的分析游标存储实例
func NewGormCursorStore(db *gorm.DB) *CursorStore {
	return &CursorStore{db: db}
}

// GetCursor 获取对话的最后分析时间
func (s *CursorStore) GetCursor(ctx context.Context, conversationID string) (time.Time, error) {
	var cursor models.AnalysisCursor
	result := s.db.WithContext(ctx).Where("conversation_id = ?", conversationID).First(&cursor)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return time.Time{}, nil // 没有找到记录，返回零值时间
		}
		return time.Time{}, result.Error
	}
	return cursor.LastAnalyzed, nil
}

// SetCursor 设置对话的最后分析时间
func (s *CursorStore) SetCursor(ctx context.Context, conversationID string, timestamp time.Time) error {
	// 尝试更新现有记录
	result := s.db.WithContext(ctx).Model(&models.AnalysisCursor{}).Where("conversation_id = ?", conversationID).Updates(map[string]interface{}{
		"last_analyzed": timestamp,
		"updated_at":    time.Now(),
	})

	// 如果没有更新任何记录，说明记录不存在，创建新记录
	if result.RowsAffected == 0 {
		cursor := models.AnalysisCursor{
			ConversationID: conversationID,
			LastAnalyzed:   timestamp,
			UpdatedAt:      time.Now(),
		}
		result = s.db.WithContext(ctx).Create(&cursor)
	}

	return result.Error
}

// GetAllCursors 获取所有对话的最后分析时间
func (s *CursorStore) GetAllCursors(ctx context.Context) (map[string]time.Time, error) {
	var cursors []models.AnalysisCursor
	result := s.db.WithContext(ctx).Find(&cursors)
	if result.Error != nil {
		return nil, result.Error
	}

	cursorMap := make(map[string]time.Time)
	for _, cursor := range cursors {
		cursorMap[cursor.ConversationID] = cursor.LastAnalyzed
	}

	return cursorMap, nil
}
