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

// SrvCtx 应用服务集合
type SrvCtx struct {
	conversationService services.ConversationService
	messageService      services.MessageService
	ragService          rag.RagService
}

type RepoCtx struct {
	conversationRepo repositories.ConversationRepository
	messageRepo      repositories.MessageRepository
	cursorRepo       repositories.CursorRepo
}

// createRepositories 创建仓库实例
func createRepositories(db *gorm.DB) *RepoCtx {
	return &RepoCtx{
		conversationRepo: gormRepo.NewConversationRepository(db),
		messageRepo:      gormRepo.NewMessageRepository(db),
		cursorRepo:       gormRepo.NewGormCursorStore(db),
	}
}

// createServices 创建服务实例
func createServices(repoCtx *RepoCtx) (*SrvCtx, error) {
	log := logger.Get(logger.DefaultLogger)
	conversationService := services.NewConversationService(repoCtx.conversationRepo)

	einoModelService, err := services.NewEinoModelService()
	if err != nil {
		log.Error(fmt.Sprintf("Failed to create model service: %v", err))
		return nil, err
	}

	ragService, err := rag.NewRagService()
	if err != nil {
		log.Error(fmt.Sprintf("Failed to create RAG service: %v", err))
		return nil, err
	}
	messageService := services.NewMessageService(repoCtx.messageRepo, repoCtx.conversationRepo, einoModelService, ragService)

	return &SrvCtx{
		conversationService: conversationService,
		messageService:      messageService,
		ragService:          ragService,
	}, nil
}

// startAnalyzer 启动分析器
func startAnalyzer(ctx context.Context, repoCtx *RepoCtx, srvCtx *SrvCtx) {
	// 创建分析器实例
	analyzer := analyzer.NewAnalyzer(repoCtx.messageRepo, repoCtx.conversationRepo, repoCtx.cursorRepo, srvCtx.ragService)
	// 每1分钟扫描一次新消息
	go analyzer.StartAnalysisScheduler(ctx, 1*time.Minute)
}

// setupServer 设置服务器
func setupServer(srvCtx *SrvCtx) *gin.Engine {
	r := gin.New()

	// 添加中间件
	r.Use(gin.Recovery())
	r.Use(cors.Default())

	api.RegisterRoutes(r, srvCtx.conversationService, srvCtx.messageService)

	return r
}

func main() {
	// 初始化日志系统
	logger.Init()
	log := logger.Get(logger.DefaultLogger)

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
	repoCtx := createRepositories(db)

	// 3. 创建服务实例
	srvCtx, err := createServices(repoCtx)
	if err != nil {
		log.Error(fmt.Sprintf("Failed to create service: %v", err))
		return
	}

	// 4. 创建并启动分析器
	analysisCtx, cancelAnalysis := context.WithCancel(context.Background())
	defer cancelAnalysis()
	startAnalyzer(analysisCtx, repoCtx, srvCtx)

	// 5. 设置服务器
	r := setupServer(srvCtx)

	// 6. 启动服务器
	port := 8080
	log.Info(fmt.Sprintf("Server starting on port %d", port))
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Error(fmt.Sprintf("Failed to start server: %v", err))
	}
}
