package gorm

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"leaner/internal/models"
)

// TestCursorStore_GetCursor 测试获取对话的最后分析时间
func TestCursorStore_GetCursor(t *testing.T) {
	// 初始化测试数据库
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	// 创建CursorStore实例
	cursorStore := NewGormCursorStore(db)

	// 创建测试上下文
	ctx := context.Background()

	// 测试场景1: 对话不存在，应该返回零值时间
	conversationID := "conv_not_exists"
	timestamp, err := cursorStore.GetCursor(ctx, conversationID)
	assert.NoError(t, err)
	assert.Equal(t, time.Time{}, timestamp)

	// 测试场景2: 对话存在，先设置时间，再获取时间
	conversationID = "conv_exists"
	testTime := time.Now()

	// 设置时间
	err = cursorStore.SetCursor(ctx, conversationID, testTime)
	assert.NoError(t, err)

	// 获取时间
	retrievedTime, err := cursorStore.GetCursor(ctx, conversationID)
	assert.NoError(t, err)
	// 由于数据库存储的精度问题，我们只比较到秒级别
	assert.Equal(t, testTime.Truncate(time.Second), retrievedTime.Truncate(time.Second))
}

// TestCursorStore_SetCursor 测试设置对话的最后分析时间
func TestCursorStore_SetCursor(t *testing.T) {
	// 初始化测试数据库
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	// 创建CursorStore实例
	cursorStore := NewGormCursorStore(db)

	// 创建测试上下文
	ctx := context.Background()

	// 测试场景1: 首次设置对话的分析时间（创建新记录）
	conversationID := "conv_new"
	testTime := time.Now()

	err := cursorStore.SetCursor(ctx, conversationID, testTime)
	assert.NoError(t, err)

	// 验证数据是否正确存储
	var cursor models.AnalysisCursor
	result := db.Where("conversation_id = ?", conversationID).First(&cursor)
	assert.NoError(t, result.Error)
	assert.Equal(t, conversationID, cursor.ConversationID)
	assert.Equal(t, testTime.Truncate(time.Second), cursor.LastAnalyzed.Truncate(time.Second))

	// 测试场景2: 更新现有对话的分析时间
	updatedTime := time.Now().Add(time.Hour)

	err = cursorStore.SetCursor(ctx, conversationID, updatedTime)
	assert.NoError(t, err)

	// 验证数据是否正确更新
	result = db.Where("conversation_id = ?", conversationID).First(&cursor)
	assert.NoError(t, result.Error)
	assert.Equal(t, conversationID, cursor.ConversationID)
	assert.Equal(t, updatedTime.Truncate(time.Second), cursor.LastAnalyzed.Truncate(time.Second))
}

// TestCursorStore_GetAllCursors 测试获取所有对话的最后分析时间
func TestCursorStore_GetAllCursors(t *testing.T) {
	// 初始化测试数据库
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	// 创建CursorStore实例
	cursorStore := NewGormCursorStore(db)

	// 创建测试上下文
	ctx := context.Background()

	// 测试场景1: 没有任何游标记录，应该返回空map
	cursors, err := cursorStore.GetAllCursors(ctx)
	assert.NoError(t, err)
	assert.Empty(t, cursors)

	// 测试场景2: 有多个游标记录，应该返回所有记录
	conversationIDs := []string{"conv_1", "conv_2", "conv_3"}
	testTimes := []time.Time{
		time.Now(),
		time.Now().Add(time.Hour),
		time.Now().Add(2 * time.Hour),
	}

	// 设置多个对话的分析时间
	for i, conversationID := range conversationIDs {
		err := cursorStore.SetCursor(ctx, conversationID, testTimes[i])
		assert.NoError(t, err)
	}

	// 获取所有游标
	retrievedCursors, err := cursorStore.GetAllCursors(ctx)
	assert.NoError(t, err)
	assert.Len(t, retrievedCursors, len(conversationIDs))

	// 验证每个游标是否正确
	for i, conversationID := range conversationIDs {
		retrievedTime, exists := retrievedCursors[conversationID]
		assert.True(t, exists)
		assert.Equal(t, testTimes[i].Truncate(time.Second), retrievedTime.Truncate(time.Second))
	}
}
