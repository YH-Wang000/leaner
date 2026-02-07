package repositories

import (
	"testing"
)

func TestInitDatabase(t *testing.T) {

	// 1. 初始化数据库连接并运行测试特定的迁移
	dbURL := "postgres://postgres:123456@localhost:5432/postgres?sslmode=disable"
	db, err := InitDatabaseWithTestMigrations(dbURL)
	if err != nil {
		t.Fatalf("Failed to initialize database with test migrations: %v", err)
	}

	// 验证数据库连接
	if db == nil {
		t.Fatalf("Database connection is nil")
	}
}
