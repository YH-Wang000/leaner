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

	"gorm.io/gorm"
)

// AppServices 应用服务集合
type AppServices struct {
	conversationService services.ConversationService
	messageService      services.MessageService
	ragService          rag.RagService
}

// ToApiServices 转换为API服务结构体
func (a *AppServices) ToApiServices() *api.Services {
	return api.NewServices(a.conversationService, a.messageService)
}

// initDatabase 初始化数据库
func initDatabase(dbURL string, log logger.Logger) (*gorm.DB, error) {
	db, err := repositories.InitDatabase(dbURL)
	if err != nil {
		log.Error(fmt.Sprintf("Failed to initialize database: %v", err))
		return nil, err
	}
	return db, nil
}

// createRepositories 创建仓库实例
func createRepositories(db *gorm.DB) (repositories.ConversationRepository, repositories.MessageRepository) {
	conversationRepo := gormRepo.NewConversationRepository(db)
	messageRepo := gormRepo.NewMessageRepository(db)
	return conversationRepo, messageRepo
}

// createServices 创建服务实例
func createServices(conversationRepo repositories.ConversationRepository, messageRepo repositories.MessageRepository) (*AppServices, error) {
	conversationService := services.NewConversationService(conversationRepo)

	einoModelService, err := services.NewEinoModelService()
	if err != nil {
		return nil, err
	}

	ragService, err := rag.NewRagService()
	if err != nil {
		return nil, err
	}
	messageService := services.NewMessageService(messageRepo, conversationRepo, einoModelService, ragService)

	return &AppServices{
		conversationService: conversationService,
		messageService:      messageService,
		ragService:          ragService,
	}, nil
}

// startAnalyzer 启动分析器
func startAnalyzer(ctx context.Context, messageRepo repositories.MessageRepository, conversationRepo repositories.ConversationRepository, ragService rag.RagService, db *gorm.DB) {
	// 创建游标存储实例
	cursorStore := analyzer.NewGormCursorStore(db)
	// 创建分析器实例
	analyzer := analyzer.NewAnalyzer(messageRepo, conversationRepo, cursorStore, ragService)
	// 每1分钟扫描一次新消息
	go analyzer.StartAnalysisScheduler(ctx, 1*time.Minute)
}

// setupServer 设置服务器
func setupServer(services *AppServices) *gin.Engine {
	r := gin.New()

	// 添加中间件
	r.Use(gin.Recovery())
	r.Use(cors.Default())

	// 创建Services结构体实例
	apiServices := services.ToApiServices()

	// 注册路由
	api.RegisterRoutes(r, apiServices)

	return r
}

// startServer 启动服务器
func startServer(r *gin.Engine, port int, log logger.Logger) error {
	log.Info(fmt.Sprintf("Server starting on port %d", port))
	return r.Run(fmt.Sprintf(":%d", port))
}

func main() {
	// 初始化日志
	log := logger.New(logger.DefaultConfig())

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 数据库连接配置
	dbURL := "postgres://postgres:123456@localhost:5432/postgres?sslmode=disable"

	// 1. 初始化数据库
	db, err := initDatabase(dbURL, log)
	if err != nil {
		return
	}

	// 2. 创建仓库实例
	conversationRepo, messageRepo := createRepositories(db)

	// 3. 创建服务实例
	services, err := createServices(conversationRepo, messageRepo)
	if err != nil {
		log.Error(fmt.Sprintf("Failed to create service: %v", err))
		return
	}

	// 4. 创建并启动分析器
	analysisCtx, cancelAnalysis := context.WithCancel(context.Background())
	defer cancelAnalysis()
	startAnalyzer(analysisCtx, messageRepo, conversationRepo, services.ragService, db)

	// 5. 设置服务器
	r := setupServer(services)

	// 6. 启动服务器
	if err := startServer(r, 8080, log); err != nil {
		log.Error(fmt.Sprintf("Failed to start server: %v", err))
	}
}
