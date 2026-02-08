package rag

import (
	"context"
	"fmt"
	"log"

	"leaner/pkg/prompt"
	"leaner/pkg/utils"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	emcp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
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
	baseTools, err := emcp.GetTools(ctx, &emcp.Config{
		Cli: cli,
	})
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
		log.Fatal(fmt.Errorf("failed to create chatmodel: %w", err))
	}
	runner := adk.NewRunner(context.Background(), adk.RunnerConfig{
		EnableStreaming: true,
		Agent:           agent,
		CheckPointStore: utils.NewInMemoryStore(),
	})

	return &defaultRagService{
		cli:    cli,
		runner: runner,
	}, nil
}

// defaultRagService 默认RAG服务实现
type defaultRagService struct {
	cli    *client.Client
	runner *adk.Runner
}

// RetrieveKnowledge 检索相关知识
func (s *defaultRagService) RetrieveKnowledge(ctx context.Context, query string, context []string, options RetrieveOptions) ([]string, error) {
	// 构建检索提示词
	var contextStr string
	for i, ctxMsg := range context {
		contextStr += fmt.Sprintf("%d. %s\n", i+1, ctxMsg)
	}

	prompt := fmt.Sprintf(`你是一个知识检索助手，需要帮助用户检索与以下查询相关的知识。

查询内容：
%s

对话上下文：
%s

请使用可用的知识检索工具，检索与上述内容相关的知识。

检索参数：
- 返回结果数量：%d
- 相关性阈值：%.2f
- 优先返回最新知识：%t

请返回最相关的知识内容，确保结果准确、全面。
`, query, contextStr, options.TopK, options.Threshold, options.Freshness)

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
			log.Printf("Error running agent for knowledge retrieval: %v\n", event.Err)
			return []string{}, event.Err
		}

		// 解析事件输出
		// 这里需要根据实际的agent返回格式进行调整
		log.Printf("Retrieved knowledge event: %+v\n", event)

		// TODO: 实现结果解析逻辑
		// 1. 解析agent返回的结果
		// 2. 提取相关知识内容
		// 3. 转换为字符串切片格式
	}

	return knowledge, nil
}

// UpdateKnowledge 更新知识
func (s *defaultRagService) UpdateKnowledge(ctx context.Context, content string) error {
	// 构建更新提示词
	prompt := fmt.Sprintf(`你是一个知识更新助手，需要将以下内容添加到知识库中。

要更新的内容：
%s

请使用可用的知识更新工具，将上述内容添加到知识库中。

请确保内容被正确处理和存储，返回更新结果。
`, content)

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
			log.Printf("Error running agent for knowledge update: %v\n", event.Err)
			return event.Err
		}

		// 解析事件输出
		// 这里需要根据实际的agent返回格式进行调整
		log.Printf("Knowledge update event: %+v\n", event)

		// TODO: 实现结果解析逻辑
		// 1. 解析agent返回的结果
		// 2. 检查更新是否成功
		// 3. 处理可能的错误
	}

	return nil
}
