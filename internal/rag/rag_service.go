package rag

import (
	"context"
	"encoding/json"
	"fmt"

	"leaner/pkg/logger"
	"leaner/pkg/prompt"
	"leaner/pkg/utils"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	emcp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

// RetrieveOptions 检索选项
type RetrieveOptions struct {
	// TopK 返回的知识数量
	TopK int
	// Threshold 相关性阈值
	Threshold float64
	// Categories 限定检索的知识类别
	Categories []string
	// Freshness 是否优先返回最新知识
	Freshness bool
}

// RagService RAG服务接口
type RagService interface {
	// RetrieveKnowledge 检索相关知识
	// ctx: 上下文
	// query: 查询语句
	// context: 对话上下文
	// options: 检索选项
	// 返回值: 相关知识列表, 错误
	RetrieveKnowledge(ctx context.Context, query string, context []string, options RetrieveOptions) ([]string, error)

	// UpdateKnowledge 更新知识
	// ctx: 上下文
	// content: 要更新的内容
	// 返回值: 错误
	UpdateKnowledge(ctx context.Context, content string) error
}

// NewRagService 创建RAG服务实例
func NewRagService() (RagService, error) {
	ctx := context.Background()
	cli := client.NewClient(transport.NewStdio("uvx", nil, "basic-memory", "mcp"))
	if err := cli.Start(ctx); err != nil {
		return nil, err
	}
	_, err := cli.Initialize(ctx, mcp.InitializeRequest{
		Params: mcp.InitializeParams{
			ProtocolVersion: mcp.LATEST_PROTOCOL_VERSION,
			ClientInfo: mcp.Implementation{
				Name:    "mcp-client",
				Version: "1.0.0",
			},
		},
	})
	if err != nil {
		return nil, err
	}
	baseTools, err := buildTools(ctx, cli)
	if err != nil {
		return nil, err
	}

	chatModel, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: "http://localhost:11434",
		Model:   "cyberuser42/DeepSeek-R1-Distill-Qwen-14B:latest",
	})
	if err != nil {
		return nil, err
	}

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "KnowledgeManager",
		Description: prompt.RagAgentDesc,
		Instruction: prompt.RagAgentIntro,
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: baseTools,
			},
		},
	})
	if err != nil {
		return nil, err
	}
	runner := adk.NewRunner(context.Background(), adk.RunnerConfig{
		Agent:           agent,
		CheckPointStore: utils.NewInMemoryStore(),
	})

	return &defaultRagService{
		cli:    cli,
		runner: runner,
	}, nil
}

func buildTools(ctx context.Context, cli *client.Client) ([]tool.BaseTool, error) {
	baseTools, err := emcp.GetTools(ctx, &emcp.Config{
		Cli: cli,
	})
	if err != nil {
		return nil, err
	}
	baseTools = append(baseTools, NewJsonValidator())
	return baseTools, nil
}

// defaultRagService 默认RAG服务实现
type defaultRagService struct {
	cli    *client.Client
	runner *adk.Runner
}

// RetrieveKnowledge 检索相关知识
func (s *defaultRagService) RetrieveKnowledge(ctx context.Context, query string, context []string, options RetrieveOptions) ([]string, error) {
	log := logger.Get(logger.AnalyzerLogger)
	// 构建检索提示词
	var contextStr string
	for i, ctxMsg := range context {
		contextStr += fmt.Sprintf("%d. %s\n", i+1, ctxMsg)
	}

	prompt := fmt.Sprintf(prompt.RetrievePrompt, query, contextStr, options.TopK, options.Threshold, options.Freshness)

	// 构建消息列表
	msgList := []*schema.Message{
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	// 调用eino agent
	eventIter := s.runner.Run(ctx, msgList)

	// 处理检索结果
	var knowledge []string
	for {
		event, ok := eventIter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return nil, event.Err
		}

		// 解析事件输出，只关注模型最终响应
		if event.Output != nil {
			lastMessage, _, err := adk.GetMessage(event)
			if err != nil {
				return nil, err
			}
			knowledge = append(knowledge, lastMessage.Content)
		}
	}

	// 检查是否检索到知识
	if len(knowledge) == 0 {
		log.Info("未检索到相关知识")
		return []string{}, nil
	}

	log.Info("知识检索成功", "count", len(knowledge))
	return knowledge, nil
}

type UpdateKnowledgeResponse struct {
	State      string `json:"state"`
	FailReason string `json:"fail_reason"`
}

// UpdateKnowledge 更新知识
func (s *defaultRagService) UpdateKnowledge(ctx context.Context, content string) error {
	log := logger.Get(logger.AnalyzerLogger)
	// 构建更新提示词
	prompt := fmt.Sprintf(prompt.UpdatePrompt, content)

	// 构建消息列表
	msgList := []*schema.Message{
		{
			Role:    schema.User,
			Content: prompt,
		},
	}

	// 调用eino agent
	eventIter := s.runner.Run(ctx, msgList)

	// 处理更新结果
	for {
		event, ok := eventIter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return event.Err
		}

		// 解析事件输出，只关注模型最终响应
		if event.Output != nil {
			lastMessage, _, err := adk.GetMessage(event)
			if err != nil {
				return err
			}
			var resp UpdateKnowledgeResponse
			if err := json.Unmarshal([]byte(lastMessage.Content), &resp); err != nil {
				return fmt.Errorf("update knowledge failed, %s", err.Error())
			}
			if resp.State != "SUCCESS" {
				return fmt.Errorf("update knowledge failed, %s", resp.FailReason)
			}
		}
	}

	// 所有事件处理完成，没有错误，说明更新成功
	log.Info("知识更新成功")
	return nil
}
