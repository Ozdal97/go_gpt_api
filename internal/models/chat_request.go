// internal/models/chat_request.go
package models

// ChatRequest, gelen JSON payload'unu temsil eder
type ChatRequest struct {
	Message string `json:"message"`
}
