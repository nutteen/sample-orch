package model

type AgentRequest struct {
	ConversationID string                 `json:"conversationId"`
	Message        string                 `json:"message"`
	Intent         string                 `json:"intent"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

type AgentResponse struct {
	Reply       string                 `json:"reply"`
	Successful  bool                   `json:"successful"`
	NeedHandoff bool                   `json:"needHandoff"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}
