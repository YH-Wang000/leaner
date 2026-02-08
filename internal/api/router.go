package api

import (
	"leaner/internal/services"

	"github.com/gin-gonic/gin"

	"leaner/internal/api/handlers"
	"leaner/internal/api/middleware"
	"leaner/pkg/logger"
)

// RegisterRoutes 注册所有API路由
// services: 包含所有服务实例的结构体
func RegisterRoutes(r *gin.Engine, conversationService services.ConversationService, messageService services.MessageService) {
	accessLogger := logger.Get(logger.AccessLogger)

	// 初始化应用运行日志logger
	appLogger := logger.Get(logger.DefaultLogger)

	// 应用trace中间件
	r.Use(middleware.Trace(accessLogger, appLogger))

	// 创建处理器实例
	conversationHandler := handlers.NewConversationHandler(conversationService)
	messageHandler := handlers.NewMessageHandler(messageService)

	// API分组
	api := r.Group("/api/v1")

	// 对话相关路由
	conversations := api.Group("/conversations")
	{
		conversations.GET("", conversationHandler.GetConversations)
		conversations.POST("", conversationHandler.CreateConversation)
		conversations.DELETE("/:conversationId", conversationHandler.DeleteConversation)

		// 消息相关路由
		conversations.GET("/:conversationId/messages", messageHandler.GetMessages)
		conversations.POST("/:conversationId/messages", messageHandler.SendMessage)
	}
}
