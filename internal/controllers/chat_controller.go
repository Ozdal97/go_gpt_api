// internal/controllers/chat_controller.go

package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"wp/internal/models"
	"wp/internal/services"
)

type ChatController struct {
	svc *services.OpenAIService
}

// Yeni controller örneği oluşturur; servis içinde .env’den anahtar yüklenip OpenAI client yaratılır
func NewChatController() (*ChatController, error) {
	svc, err := services.NewOpenAIService()
	if err != nil {
		return nil, err
	}
	return &ChatController{svc: svc}, nil
}

// Handle, gelen JSON body’yi okur, asistan servisine iletir, JSON yanıt döner
func (c *ChatController) Handle(w http.ResponseWriter, r *http.Request) {
	// 1) İstek gövdesindeki JSON’u modelleniyoruz
	var req models.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "geçersiz JSON", http.StatusBadRequest)
		return
	}
	if req.Message == "" {
		http.Error(w, "`message` alanı boş olamaz", http.StatusBadRequest)
		return
	}

	// 2) Servis aracılığıyla GPT’den yanıt al
	reply, err := c.svc.GetReply(context.Background(), req.Message)
	if err != nil {
		http.Error(w, "asistan yanıt verirken hata oluştu", http.StatusInternalServerError)
		return
	}

	// 3) JSON başlığı ayarla ve encode et
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ChatResponse{
		Reply: reply,
	})
}
