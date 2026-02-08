package main

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"leaner/internal/analyzer"
	"leaner/internal/api"
	"leaner/internal/rag"
	"leaner/internal/repositories"
	gormRepo "leaner/internal/repositories/gorm"
	"leaner/internal/services"
	"leaner/pkg/logger"
)

func main() {
	// 初始化日志
	log := logger.New(logger.DefaultConfig())

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 数据库连接配置
	dbURL := "postgres://postgres:123456@localhost:5432/postgres?sslmode=disable"

	// 1. 初始化数据库
	db, err := repositories.InitDatabase(dbURL)
	if err != nil {
		log.Error(fmt.Sprintf("Failed to initialize database: %v", err))
		return
	}

	// 2. 创建仓库实例
	conversationRepo := gormRepo.NewConversationRepository(db)
	messageRepo := gormRepo.NewMessageRepository(db)

	// 3. 创建服务实例
	conversationService := services.NewConversationService(conversationRepo)
	einoModelService, err := services.NewEinoModelService()
	if err != nil {
		log.Error(fmt.Sprintf("Failed to initialize model service: %v", err))
		return
	}
	// 创建RAG服务实例
	ragService := rag.NewRagService()
	messageService := services.NewMessageService(messageRepo, conversationRepo, einoModelService, ragService)

	// 4. 创建并启动分析器
	analysisCtx, cancelAnalysis := context.WithCancel(context.Background())
	defer cancelAnalysis()

	// 创建游标存储实例
	cursorStore := analyzer.NewGormCursorStore(db)
	// 创建分析器实例
	analyzer := analyzer.NewAnalyzer(messageRepo, conversationRepo, cursorStore, ragService)
	// 每1分钟扫描一次新消息
	go analyzer.StartAnalysisScheduler(analysisCtx, 1*time.Minute)

	// 4. 创建Gin引擎
	r := gin.New()

	// 5. 添加中间件
	r.Use(gin.Recovery())
	r.Use(cors.Default())

	// 6. 创建Services结构体实例
	services := api.NewServices(conversationService, messageService)

	// 7. 注册路由
	api.RegisterRoutes(r, services)

	// 8. 启动服务器
	port := 8080
	log.Info(fmt.Sprintf("Server starting on port %d", port))
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Error(fmt.Sprintf("Failed to start server: %v", err))
	}
}
