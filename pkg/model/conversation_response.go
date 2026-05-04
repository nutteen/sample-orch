package model

type ConversationResponse struct {
	ConversationID string                 `json:"conversationId"`
	Reply          string                 `json:"reply"`
	Intent         string                 `json:"intent"`
	Action         string                 `json:"action"`
	Agent          string                 `json:"agent,omitempty"`
	NeedHandoff    bool                   `json:"needHandoff"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}
