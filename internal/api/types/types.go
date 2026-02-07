package types

// Conversation 对话模型
type Conversation struct {
	ID        string `json:"id" binding:"required"`
	Title     string `json:"title" binding:"required"`
	CreatedAt string `json:"createdAt" binding:"required"`
}

// Message 消息模型
type Message struct {
	ID             string `json:"id" binding:"required"`
	ConversationID string `json:"conversationId" binding:"required"`
	Role           string `json:"role" binding:"required,oneof=user assistant"`
	Content        string `json:"content" binding:"required"`
	CreatedAt      string `json:"createdAt" binding:"required"`
}

// CreateConversationRequest 对话创建请求
type CreateConversationRequest struct {
	Title string `json:"title" binding:"required,min=1,max=100"`
}

// MessageRequest 消息发送请求
type MessageRequest struct {
	Content string `json:"content" binding:"required,min=1,max=4000"`
}

// StreamResponse 流式响应模型
type StreamResponse struct {
	ID      string   `json:"id" binding:"required"`
	Object  string   `json:"object" binding:"required,oneof=chat.completion chat.completion.chunk"`
	Created int64    `json:"created" binding:"required"`
	Model   string   `json:"model" binding:"required"`
	Choices []Choice `json:"choices" binding:"required"`
}

// Choice 选择项
type Choice struct {
	Index        int    `json:"index" binding:"required"`
	Delta        Delta  `json:"delta" binding:"required"`
	FinishReason string `json:"finish_reason" binding:"omitempty,oneof=stop length content_filter null"`
}

// Delta 增量
type Delta struct {
	Role    string `json:"role,omitempty" binding:"omitempty,oneof=user assistant"`
	Content string `json:"content,omitempty"`
}

// ErrorResponse 错误响应模型
type ErrorResponse struct {
	Code    int    `json:"code" binding:"required"`
	Message string `json:"message" binding:"required"`
}

// ConversationListResponse 对话列表响应
type ConversationListResponse struct {
	Total         int64          `json:"total" binding:"required"`
	Page          int            `json:"page" binding:"required"`
	Limit         int            `json:"limit" binding:"required"`
	Conversations []Conversation `json:"conversations" binding:"required"`
}

// MessageListResponse 消息列表响应
type MessageListResponse struct {
	Messages []Message `json:"messages" binding:"required"`
	HasMore  bool      `json:"hasMore" binding:"required"`
}
