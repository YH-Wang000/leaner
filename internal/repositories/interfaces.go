package repositories

import (
	"context"
	"time"

	"leaner/internal/models"
)

// ConversationRepository 对话仓库接口
type ConversationRepository interface {
	// GetConversations 获取对话列表
	// ctx: 上下文
	// page: 页码
	// limit: 每页数量
	// 返回值: 对话列表, 总数量, 错误
	GetConversations(ctx context.Context, page, limit int) ([]models.Conversation, int64, error)

	// CreateConversation 创建新对话
	// ctx: 上下文
	// title: 对话标题
	// 返回值: 对话, 错误
	CreateConversation(ctx context.Context, title string) (models.Conversation, error)

	// DeleteConversation 删除对话
	// ctx: 上下文
	// id: 对话ID
	// 返回值: 错误
	DeleteConversation(ctx context.Context, id string) error

	// GetConversationByID 根据ID获取对话
	// ctx: 上下文
	// id: 对话ID
	// 返回值: 对话, 错误
	GetConversationByID(ctx context.Context, id string) (models.Conversation, error)
}

// MessageRepository 消息仓库接口
type MessageRepository interface {
	// GetMessages 获取对话内历史消息列表
	// ctx: 上下文
	// conversationID: 对话ID
	// limit: 返回消息数量
	// before: 获取此时间戳之前的消息
	// after: 获取此时间戳之后的消息
	// 返回值: 消息列表, 是否有更多, 错误
	GetMessages(ctx context.Context, conversationID string, limit int, before, after string) ([]models.Message, bool, error)

	// CreateMessage 创建消息
	// ctx: 上下文
	// message: 消息对象
	// 返回值: 消息, 错误
	CreateMessage(ctx context.Context, message models.Message) error

	// GetMessageByID 根据ID获取消息
	// ctx: 上下文
	// id: 消息ID
	// 返回值: 消息, 错误
	GetMessageByID(ctx context.Context, id string) (models.Message, error)

	// DeleteMessagesByConversationID 根据对话ID删除所有消息
	// ctx: 上下文
	// conversationID: 对话ID
	// 返回值: 错误
	DeleteMessagesByConversationID(ctx context.Context, conversationID string) error
}

// CursorRepo 分析游标存储接口
type CursorRepo interface {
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
