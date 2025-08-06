// internal/models/chat_response.go
package models

// ChatResponse, API’nin döneceği JSON yapısını temsil eder
type ChatResponse struct {
	Reply string `json:"reply"`
}
