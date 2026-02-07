package analyzer

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// AnalysisCursor 分析游标模型
type AnalysisCursor struct {
	ConversationID string    `gorm:"primaryKey;column:conversation_id" json:"conversation_id"`
	LastAnalyzed   time.Time `gorm:"column:last_analyzed" json:"last_analyzed"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName 指定表名
func (AnalysisCursor) TableName() string {
	return "analysis_cursors"
}

// GormCursorStore 基于GORM的分析游标存储实现
type GormCursorStore struct {
	db *gorm.DB
}

// NewGormCursorStore 创建基于GORM的分析游标存储实例
func NewGormCursorStore(db *gorm.DB) *GormCursorStore {
	return &GormCursorStore{db: db}
}

// GetCursor 获取对话的最后分析时间
func (s *GormCursorStore) GetCursor(ctx context.Context, conversationID string) (time.Time, error) {
	var cursor AnalysisCursor
	result := s.db.WithContext(ctx).Where("conversation_id = ?", conversationID).First(&cursor)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return time.Time{}, nil // 没有找到记录，返回零值时间
		}
		return time.Time{}, result.Error
	}
	return cursor.LastAnalyzed, nil
}

// SetCursor 设置对话的最后分析时间
func (s *GormCursorStore) SetCursor(ctx context.Context, conversationID string, timestamp time.Time) error {
	// 尝试更新现有记录
	result := s.db.WithContext(ctx).Model(&AnalysisCursor{}).Where("conversation_id = ?", conversationID).Updates(map[string]interface{}{
		"last_analyzed": timestamp,
		"updated_at":    time.Now(),
	})

	// 如果没有更新任何记录，说明记录不存在，创建新记录
	if result.RowsAffected == 0 {
		cursor := AnalysisCursor{
			ConversationID: conversationID,
			LastAnalyzed:   timestamp,
			UpdatedAt:      time.Now(),
		}
		result = s.db.WithContext(ctx).Create(&cursor)
	}

	return result.Error
}

// GetAllCursors 获取所有对话的最后分析时间
func (s *GormCursorStore) GetAllCursors(ctx context.Context) (map[string]time.Time, error) {
	var cursors []AnalysisCursor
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
