package analyzer

import (
	"context"
	"strings"
	"time"

	"leaner/internal/models"
	"leaner/internal/rag"
	"leaner/internal/repositories"
	"leaner/pkg/logger"
)

// Analyzer 消息分析器
type Analyzer struct {
	msgRepo      repositories.MessageRepository
	convRepo     repositories.ConversationRepository
	cursorStore  repositories.CursorRepo // 分析游标存储
	ragService   rag.RagService          // RAG服务
	lastAnalyzed map[string]time.Time    // 内存中的分析游标缓存
}

// NewAnalyzer 创建消息分析器实例
func NewAnalyzer(
	msgRepo repositories.MessageRepository,
	convRepo repositories.ConversationRepository,
	cursorRepo repositories.CursorRepo,
	ragService rag.RagService,
) *Analyzer {
	return &Analyzer{
		msgRepo:      msgRepo,
		convRepo:     convRepo,
		cursorStore:  cursorRepo,
		ragService:   ragService,
		lastAnalyzed: make(map[string]time.Time),
	}
}

// StartAnalysisScheduler 启动分析调度器
func (a *Analyzer) StartAnalysisScheduler(ctx context.Context, interval time.Duration) {
	log := logger.Get(logger.AnalyzerLogger)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Info("Starting message analysis scheduler")

	// 从持久化存储加载分析游标
	if a.cursorStore != nil {
		cursors, err := a.cursorStore.GetAllCursors(ctx)
		if err != nil {
			log.Error("Error loading cursors", "error", err)
		} else {
			a.lastAnalyzed = cursors
			log.Info("Loaded analysis cursors from storage", "count", len(cursors))
		}
	}

	// 立即执行一次分析
	a.analyzeNewMessages(ctx)

	// 定期执行分析
	for {
		select {
		case <-ticker.C:
			a.analyzeNewMessages(ctx)
		case <-ctx.Done():
			log.Info("Stopping message analysis scheduler")
			return
		}
	}
}

// analyzeNewMessages 分析新消息
func (a *Analyzer) analyzeNewMessages(ctx context.Context) {
	log := logger.Get(logger.AnalyzerLogger)
	log.Info("Scanning for new messages")

	// 获取所有对话
	conversations, _, err := a.convRepo.GetConversations(ctx, 1, 1000) // 假设最多1000个对话
	if err != nil {
		log.Error("Error getting conversations", "error", err)
		return
	}

	for _, conv := range conversations {
		// 获取对话的最后分析时间
		lastAnalyzed, exists := a.lastAnalyzed[conv.ID]
		if !exists {
			lastAnalyzed = time.Time{} // 默认为零值，表示从未分析过
		}

		// 获取最后分析时间之后的消息
		messages, _, err := a.msgRepo.GetMessages(ctx, conv.ID, 100, "", lastAnalyzed.Format(time.RFC3339))
		if err != nil {
			log.Error("Error getting messages for conversation", "conversationID", conv.ID, "error", err)
			continue
		}

		// 如果有新消息，启动分析任务
		if len(messages) > 0 {
			log.Info("Found new messages for conversation", "count", len(messages), "conversationID", conv.ID)
			err := a.startAnalysisTask(conv.ID, messages)

			// 只有分析成功才更新游标
			if err == nil {
				// 更新最后分析时间为当前时间
				newCursorTime := time.Now()
				a.lastAnalyzed[conv.ID] = newCursorTime

				// 持久化到存储
				if a.cursorStore != nil {
					err := a.cursorStore.SetCursor(ctx, conv.ID, newCursorTime)
					if err != nil {
						log.Error("Error saving cursor for conversation", "conversationID", conv.ID, "error", err)
					} else {
						log.Info("Saved analysis cursor for conversation", "conversationID", conv.ID)
					}
				}
			} else {
				log.Warn("Analysis task failed for conversation, skipping cursor update", "conversationID", conv.ID)
			}
		}
	}
}

// startAnalysisTask 启动分析任务
func (a *Analyzer) startAnalysisTask(conversationID string, messages []models.Message) error {
	// 这里是分析任务的启动逻辑
	// 由于是外部系统，我们可以模拟一个HTTP请求或消息队列发送
	log := logger.Get(logger.AnalyzerLogger)
	log.Info("Starting analysis task for conversation", "conversationID", conversationID, "messageCount", len(messages))

	// 构建知识内容
	var contentBuilder strings.Builder
	contentBuilder.WriteString("对话ID: " + conversationID + "\n")
	contentBuilder.WriteString("对话内容:\n")

	for _, msg := range messages {
		contentBuilder.WriteString(msg.Role + ": " + msg.Content + "\n")
	}

	// 如果有RAG服务，更新知识
	if a.ragService != nil {
		err := a.ragService.UpdateKnowledge(context.Background(), contentBuilder.String())
		if err != nil {
			log.Error("Error updating knowledge", "conversationID", conversationID, "error", err)
			return err
		} else {
			log.Info("Successfully updated knowledge for conversation", "conversationID", conversationID)
		}
	}

	// TODO: 实现与外部分析系统的集成
	// 例如：发送HTTP请求、写入消息队列等

	return nil
}
