package models

import "time"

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