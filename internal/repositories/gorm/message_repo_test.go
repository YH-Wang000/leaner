package gorm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"leaner/internal/models"
)

// TestMessageRepository_GetMessages 测试获取消息列表
func TestMessageRepository_GetMessages(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewMessageRepository(db)

	// 插入测试数据
	conversations, _ := seedTestData(t, db, 2, 5)
	testConversation := conversations[0]

	t.Run("正常情况：有效参数", func(t *testing.T) {
		resultMessages, hasMore, err := repo.GetMessages(context.Background(), testConversation.ID, 5, "", "")

		assert.NoError(t, err)
		assert.False(t, hasMore)
		assert.Len(t, resultMessages, 5)
	})

	t.Run("正常情况：只有before", func(t *testing.T) {
		resultMessages, hasMore, err := repo.GetMessages(context.Background(), testConversation.ID, 5, "2026-12-31T23:59:59Z", "")

		assert.NoError(t, err)
		assert.False(t, hasMore)
		assert.Len(t, resultMessages, 5)
	})

	t.Run("正常情况：只有after", func(t *testing.T) {
		resultMessages, hasMore, err := repo.GetMessages(context.Background(), testConversation.ID, 5, "", "2025-01-01T00:00:00Z")

		assert.NoError(t, err)
		assert.False(t, hasMore)
		assert.Len(t, resultMessages, 5)
	})

	t.Run("边界情况：limit=0", func(t *testing.T) {
		resultMessages, hasMore, err := repo.GetMessages(context.Background(), testConversation.ID, 0, "", "")

		assert.NoError(t, err)
		assert.False(t, hasMore)
		assert.Len(t, resultMessages, 5) // 实际只有5条测试数据
	})

	t.Run("错误情况：before和after同时存在", func(t *testing.T) {
		resultMessages, hasMore, err := repo.GetMessages(context.Background(), testConversation.ID, 5, "2026-12-31T23:59:59Z", "2025-01-01T00:00:00Z")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "before and after parameters cannot exist simultaneously")
		assert.Nil(t, resultMessages)
		assert.False(t, hasMore)
	})

	t.Run("错误情况：对话不存在", func(t *testing.T) {
		resultMessages, hasMore, err := repo.GetMessages(context.Background(), "conv_not_exists", 5, "", "")

		assert.NoError(t, err) // 对话不存在时，返回空列表，不返回错误
		assert.False(t, hasMore)
		assert.Len(t, resultMessages, 0)
	})
}

// TestMessageRepository_CreateMessage 测试创建消息
func TestMessageRepository_CreateMessage(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewMessageRepository(db)

	// 先创建一个对话
	testConversation := models.Conversation{
		ID:    "conv_test",
		Title: "Test Conversation",
	}
	if err := db.Create(&testConversation).Error; err != nil {
		t.Fatalf("创建测试对话失败: %v", err)
	}

	t.Run("正常情况：有效消息", func(t *testing.T) {
		message := models.Message{
			ConversationID: testConversation.ID,
			Role:           "user",
			Content:        "Test Message",
		}

		resultMessage, err := repo.CreateMessage(context.Background(), message)

		assert.NoError(t, err)
		assert.NotEmpty(t, resultMessage.ID)
		assert.Equal(t, testConversation.ID, resultMessage.ConversationID)
		assert.Equal(t, "user", resultMessage.Role)
		assert.Equal(t, "Test Message", resultMessage.Content)

		// 验证数据是否已插入数据库
		var count int64
		db.Model(&models.Message{}).Where("id = ?", resultMessage.ID).Count(&count)
		assert.Equal(t, int64(1), count)
	})

	t.Run("正常情况：自动生成ID", func(t *testing.T) {
		message := models.Message{
			ConversationID: testConversation.ID,
			Role:           "user",
			Content:        "Test Message with Auto ID",
		}

		resultMessage, err := repo.CreateMessage(context.Background(), message)

		assert.NoError(t, err)
		assert.NotEmpty(t, resultMessage.ID)
		assert.Equal(t, testConversation.ID, resultMessage.ConversationID)
	})

	t.Run("错误情况：对话不存在（外键约束）", func(t *testing.T) {
		message := models.Message{
			ConversationID: "conv_not_exists",
			Role:           "user",
			Content:        "Test Message",
		}

		resultMessage, err := repo.CreateMessage(context.Background(), message)

		assert.Error(t, err) // 外键约束会导致错误
		assert.Equal(t, models.Message{}, resultMessage)
	})
}

// TestMessageRepository_GetMessageByID 测试根据ID获取消息
func TestMessageRepository_GetMessageByID(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewMessageRepository(db)

	// 插入测试数据
	_, messages := seedTestData(t, db, 1, 1)
	testMessage := messages[0]

	t.Run("正常情况：有效ID", func(t *testing.T) {
		resultMessage, err := repo.GetMessageByID(context.Background(), testMessage.ID)

		assert.NoError(t, err)
		assert.Equal(t, testMessage.ID, resultMessage.ID)
		assert.Equal(t, testMessage.ConversationID, resultMessage.ConversationID)
		assert.Equal(t, testMessage.Role, resultMessage.Role)
		assert.Equal(t, testMessage.Content, resultMessage.Content)
	})

	t.Run("错误情况：ID不存在", func(t *testing.T) {
		resultMessage, err := repo.GetMessageByID(context.Background(), "msg_not_exists")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "message not found")
		assert.Equal(t, models.Message{}, resultMessage)
	})

	t.Run("边界情况：空ID", func(t *testing.T) {
		resultMessage, err := repo.GetMessageByID(context.Background(), "")

		// 空ID会导致SQL错误
		assert.Error(t, err)
		assert.Equal(t, models.Message{}, resultMessage)
	})
}

// TestMessageRepository_DeleteMessagesByConversationID 测试根据对话ID删除所有消息
func TestMessageRepository_DeleteMessagesByConversationID(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewMessageRepository(db)

	// 插入测试数据
	conversations, _ := seedTestData(t, db, 2, 5)
	testConversation := conversations[0]
	expectedMsgCount := 5

	t.Run("正常情况：有效对话ID", func(t *testing.T) {
		// 验证删除前的消息数量
		var count int64
		db.Model(&models.Message{}).Where("conversation_id = ?", testConversation.ID).Count(&count)
		assert.Equal(t, int64(expectedMsgCount), count)

		// 执行删除
		err := repo.DeleteMessagesByConversationID(context.Background(), testConversation.ID)
		assert.NoError(t, err)

		// 验证删除后的消息数量
		db.Model(&models.Message{}).Where("conversation_id = ?", testConversation.ID).Count(&count)
		assert.Equal(t, int64(0), count)
	})

	t.Run("错误情况：对话不存在", func(t *testing.T) {
		// 删除不存在对话的消息不会返回错误
		err := repo.DeleteMessagesByConversationID(context.Background(), "conv_not_exists")
		assert.NoError(t, err)
	})

	t.Run("边界情况：空对话ID", func(t *testing.T) {
		// 空对话ID会导致SQL错误
		err := repo.DeleteMessagesByConversationID(context.Background(), "")
		assert.Error(t, err)
	})
}
