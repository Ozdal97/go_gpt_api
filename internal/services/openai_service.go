// internal/services/openai_service.go

package services

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
	openai "github.com/sashabaranov/go-openai"
)

// OpenAIService, GPT istemcisini sarar
type OpenAIService struct {
	client *openai.Client
}

// NewOpenAIService, .env veya ortam değişkeninden anahtarı yükler ve Client oluşturur
func NewOpenAIService() (*OpenAIService, error) {
	if err := godotenv.Load(); err != nil {
		log.Println(".env yüklenemedi, ortam değişkenlerinden devam ediliyor")
	}
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, errors.New("OPENAI_API_KEY bulunamadı")
	}
	client := openai.NewClient(apiKey)
	return &OpenAIService{client: client}, nil
}

// GetReply, kullanıcı mesajını alır ve GPT’den dönen cevabı geri verir
func (s *OpenAIService) GetReply(ctx context.Context, userMsg string) (string, error) {
	resp, err := s.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT3Dot5Turbo, // veya openai.GPT4
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: "Sen yardımsever bir asistan olarak cevap vereceksin.",
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: userMsg,
			},
		},
	})
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content, nil
}
