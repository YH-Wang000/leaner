package gorm

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"leaner/internal/models"
	"leaner/internal/repositories"
	"gorm.io/gorm"
)

// 测试数据库连接字符串
const testDBURL = "postgres://postgres:123456@localhost:5432/postgres?sslmode=disable"

// setupTestDB 初始化测试数据库
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	// 初始化数据库连接
	db, err := repositories.InitDatabaseWithoutMigration(testDBURL)
	assert.NoError(t, err)

	// 自动迁移表结构（先迁移conversation表，再迁移message表，因为有外键约束）
	if err := db.AutoMigrate(&models.Conversation{}); err != nil {
		t.Fatalf("自动迁移conversation表结构失败: %v", err)
	}

	if err := db.AutoMigrate(&models.Message{}); err != nil {
		t.Fatalf("自动迁移message表结构失败: %v", err)
	}

	// 自动迁移分析游标表结构
	if err := db.AutoMigrate(&models.AnalysisCursor{}); err != nil {
		t.Fatalf("自动迁移analysis_cursors表结构失败: %v", err)
	}

	return db
}

// teardownTestDB 清理测试数据库
func teardownTestDB(t *testing.T, db *gorm.DB) {
	t.Helper()

	// 清理分析游标表数据
	if err := db.Exec("DELETE FROM analysis_cursors").Error; err != nil {
		t.Logf("清理analysis_cursors表数据失败: %v", err)
	}

	// 先清理message表数据，再清理conversation表数据，因为有外键约束
	if err := db.Exec("DELETE FROM messages").Error; err != nil {
		t.Logf("清理message表数据失败: %v", err)
	}

	if err := db.Exec("DELETE FROM conversations").Error; err != nil {
		t.Logf("清理conversation表数据失败: %v", err)
	}
}

// seedTestData 插入测试数据
func seedTestData(t *testing.T, db *gorm.DB, convCount, msgPerConvCount int) ([]models.Conversation, []models.Message) {
	t.Helper()

	var conversations []models.Conversation
	var messages []models.Message

	// 先插入对话数据
	for i := 0; i < convCount; i++ {
		conv := models.Conversation{
			ID:    fmt.Sprintf("conv_%d", i),
			Title: fmt.Sprintf("Test Conversation %d", i),
		}

		if err := db.Create(&conv).Error; err != nil {
			t.Fatalf("插入对话测试数据失败: %v", err)
		}

		conversations = append(conversations, conv)

		// 为每个对话插入消息数据
		for j := 0; j < msgPerConvCount; j++ {
			msg := models.Message{
				ID:             fmt.Sprintf("msg_%d_%d", i, j),
				ConversationID: conv.ID,
				Role:           "user",
				Content:        fmt.Sprintf("Test Message %d-%d", i, j),
			}

			if err := db.Create(&msg).Error; err != nil {
				t.Fatalf("插入消息测试数据失败: %v", err)
			}

			messages = append(messages, msg)
		}
	}

	return conversations, messages
}
