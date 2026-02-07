package gorm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"leaner/internal/models"
)

// TestConversationRepository_GetConversations 测试获取对话列表
func TestConversationRepository_GetConversations(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewConversationRepository(db)

	// 插入测试数据
	seedTestData(t, db, 5, 0)

	t.Run("正常情况：有效分页参数", func(t *testing.T) {
		conversations, total, err := repo.GetConversations(context.Background(), 1, 5)

		assert.NoError(t, err)
		assert.Equal(t, int64(5), total)
		assert.Len(t, conversations, 5)
	})

	t.Run("边界情况：page=0", func(t *testing.T) {
		conversations, total, err := repo.GetConversations(context.Background(), 0, 5)

		assert.NoError(t, err)
		assert.Equal(t, int64(5), total)
		assert.Len(t, conversations, 5)
	})

	t.Run("边界情况：limit=0", func(t *testing.T) {
		conversations, total, err := repo.GetConversations(context.Background(), 1, 0)

		assert.NoError(t, err)
		assert.Equal(t, int64(5), total)
		assert.Len(t, conversations, 5) // 实际只有5条测试数据
	})

	t.Run("边界情况：分页超出范围", func(t *testing.T) {
		conversations, total, err := repo.GetConversations(context.Background(), 10, 5)

		assert.NoError(t, err)
		assert.Equal(t, int64(5), total)
		assert.Len(t, conversations, 0)
	})
}

// TestConversationRepository_CreateConversation 测试创建对话
func TestConversationRepository_CreateConversation(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewConversationRepository(db)

	t.Run("正常情况：有效标题", func(t *testing.T) {
		conversation, err := repo.CreateConversation(context.Background(), "Test Title")

		assert.NoError(t, err)
		assert.NotEmpty(t, conversation.ID)
		assert.Equal(t, "Test Title", conversation.Title)

		// 验证数据是否已插入数据库
		var count int64
		db.Model(&models.Conversation{}).Where("id = ?", conversation.ID).Count(&count)
		assert.Equal(t, int64(1), count)
	})

	t.Run("边界情况：空标题", func(t *testing.T) {
		conversation, err := repo.CreateConversation(context.Background(), "")

		assert.NoError(t, err)
		assert.NotEmpty(t, conversation.ID)
		assert.Empty(t, conversation.Title)

		// 验证数据是否已插入数据库
		var count int64
		db.Model(&models.Conversation{}).Where("id = ?", conversation.ID).Count(&count)
		assert.Equal(t, int64(1), count)
	})
}

// TestConversationRepository_DeleteConversation 测试删除对话
func TestConversationRepository_DeleteConversation(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewConversationRepository(db)

	// 插入测试数据
	testConversation := models.Conversation{
		ID:    "conv_test",
		Title: "Test Conversation",
	}
	if err := db.Create(&testConversation).Error; err != nil {
		t.Fatalf("插入测试数据失败: %v", err)
	}

	t.Run("正常情况：有效ID", func(t *testing.T) {
		err := repo.DeleteConversation(context.Background(), "conv_test")

		assert.NoError(t, err)

		// 验证数据是否已删除
		var count int64
		db.Model(&models.Conversation{}).Where("id = ?", "conv_test").Count(&count)
		assert.Equal(t, int64(0), count)
	})

	t.Run("错误情况：ID不存在", func(t *testing.T) {
		err := repo.DeleteConversation(context.Background(), "conv_not_exists")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "conversation not found")
	})

	t.Run("边界情况：空ID", func(t *testing.T) {
		err := repo.DeleteConversation(context.Background(), "")

		// 空ID会导致SQL错误
		assert.Error(t, err)
	})
}

// TestConversationRepository_GetConversationByID 测试根据ID获取对话
func TestConversationRepository_GetConversationByID(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewConversationRepository(db)

	// 插入测试数据
	testConversation := models.Conversation{
		ID:    "conv_test",
		Title: "Test Conversation",
	}
	if err := db.Create(&testConversation).Error; err != nil {
		t.Fatalf("插入测试数据失败: %v", err)
	}

	t.Run("正常情况：有效ID", func(t *testing.T) {
		conversation, err := repo.GetConversationByID(context.Background(), "conv_test")

		assert.NoError(t, err)
		assert.Equal(t, "conv_test", conversation.ID)
		assert.Equal(t, "Test Conversation", conversation.Title)
	})

	t.Run("错误情况：ID不存在", func(t *testing.T) {
		conversation, err := repo.GetConversationByID(context.Background(), "conv_not_exists")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "conversation not found")
		assert.Equal(t, models.Conversation{}, conversation)
	})

	t.Run("边界情况：空ID", func(t *testing.T) {
		conversation, err := repo.GetConversationByID(context.Background(), "")

		// 空ID会导致SQL错误
		assert.Error(t, err)
		assert.Equal(t, models.Conversation{}, conversation)
	})
}
