package model

// StreamChunk is one incremental part of a streaming chat response.
type StreamChunk struct {
	Content string `json:"content,omitempty"`
	Done    bool   `json:"done,omitempty"`
}
