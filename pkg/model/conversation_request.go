package model

type ConversationRequest struct {
	Message  string                 `json:"message" validate:"required"`
	Channel  string                 `json:"channel,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}
