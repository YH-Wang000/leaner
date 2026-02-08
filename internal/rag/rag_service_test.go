package rag_test

import (
	"context"

	"github.com/stretchr/testify/mock"

	"leaner/internal/rag"
)

// MockRagService 模拟RAG服务，实现RagService接口
type MockRagService struct {
	mock.Mock
}

// RetrieveKnowledge 模拟检索知识
func (m *MockRagService) RetrieveKnowledge(ctx context.Context, query string, context []string, options rag.RetrieveOptions) ([]string, error) {
	args := m.Called(ctx, query, context, options)
	return args.Get(0).([]string), args.Error(1)
}

// UpdateKnowledge 模拟更新知识
func (m *MockRagService) UpdateKnowledge(ctx context.Context, content string) error {
	args := m.Called(ctx, content)
	return args.Error(0)
}
