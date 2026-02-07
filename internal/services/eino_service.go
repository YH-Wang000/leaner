package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type EinoModelService struct {
	runner *adk.Runner
}

func NewEinoModelService() (ModelService, error) {
	ctx := context.Background()
	chatModel, err := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: "http://localhost:11434",
		Model:   "cyberuser42/DeepSeek-R1-Distill-Qwen-14B:latest",
	})
	if err != nil {
		return nil, err
	}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "LearnerAssistant",
		Description: "An agent that can help user to learn new things",
		Instruction: "You are an helpful assistant. Based on the user's request, give your answer, do not try to explain your answer, just be relax and show your answer.",
		Model:       chatModel,
	})
	if err != nil {
		log.Fatal(fmt.Errorf("failed to create chatmodel: %w", err))
	}
	runner := adk.NewRunner(context.Background(), adk.RunnerConfig{
		EnableStreaming: true,
		Agent:           agent,
		CheckPointStore: NewInMemoryStore(),
	})
	return &EinoModelService{
		runner: runner,
	}, nil
}

func (e *EinoModelService) GenerateResponse(ctx context.Context, messages []ModelMessage, callback func(chunk string) error) error {
	if callback == nil {
		return errors.New("callback is nil")
	}
	msgList := make([]*schema.Message, 0, len(messages))
	for _, m := range messages {
		msgList = append(msgList, Trans(m))
	}
	eventIter := e.runner.Run(ctx, msgList)
	for {
		event, ok := eventIter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return event.Err
		}
		for {
			message, err := event.Output.MessageOutput.MessageStream.Recv()
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return err
			}
			if message.Role != schema.Assistant {
				continue
			}
			if cbErr := callback(message.Content); cbErr != nil {
				return cbErr
			}
		}
	}
	return nil
}

func NewInMemoryStore() compose.CheckPointStore {
	return &inMemoryStore{
		mem: map[string][]byte{},
	}
}

type inMemoryStore struct {
	mem map[string][]byte
}

func (i *inMemoryStore) Set(ctx context.Context, key string, value []byte) error {
	i.mem[key] = value
	return nil
}

func (i *inMemoryStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	v, ok := i.mem[key]
	return v, ok, nil
}

var roleMap = map[string]schema.RoleType{
	MsgRoleUser:      schema.User,
	MsgRoleAssistant: schema.Assistant,
}

func Trans(m ModelMessage) *schema.Message {
	msg := &schema.Message{
		Content: m.Content,
	}
	if roleType, ok := roleMap[m.Role]; ok {
		msg.Role = roleType
	} else {
		msg.Role = schema.System
	}
	return msg
}
