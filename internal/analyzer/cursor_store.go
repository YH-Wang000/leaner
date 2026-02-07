package analyzer

import (
	"context"
	"time"
)

// CursorStore 分析游标存储接口
type CursorStore interface {
	// GetCursor 获取对话的最后分析时间
	// conversationID: 对话ID
	// 返回值: 最后分析时间, 错误
	GetCursor(ctx context.Context, conversationID string) (time.Time, error)

	// SetCursor 设置对话的最后分析时间
	// conversationID: 对话ID
	// timestamp: 最后分析时间
	// 返回值: 错误
	SetCursor(ctx context.Context, conversationID string, timestamp time.Time) error

	// GetAllCursors 获取所有对话的最后分析时间
	// 返回值: 对话ID到最后分析时间的映射, 错误
	GetAllCursors(ctx context.Context) (map[string]time.Time, error)
}
