package repositories

import (
	"embed"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDatabase 初始化数据库连接和迁移
func InitDatabase(dbURL string) (*gorm.DB, error) {
	// 初始化GORM连接
	db, err := initGORM(dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// 运行数据库迁移
	if err := runMigrations(dbURL); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

// InitDatabaseWithoutMigration 初始化数据库连接但不运行迁移
func InitDatabaseWithoutMigration(dbURL string) (*gorm.DB, error) {
	// 初始化GORM连接
	db, err := initGORM(dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return db, nil
}

//go:embed gorm/migrations/*
var migrateScripts embed.FS

// runMigrations 运行数据库迁移
func runMigrations(dbURL string) error {
	sourceDriver, err := iofs.New(migrateScripts, "gorm/migrations")
	if err != nil {
		return err
	}

	m, err := migrate.NewWithSourceInstance("embed", sourceDriver, dbURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}

	// 运行迁移
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// initGORM 初始化GORM连接
func initGORM(dbURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open gorm connection: %w", err)
	}

	// 获取底层的sql.DB以设置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}
