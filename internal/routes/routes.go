package routes

import (
	"log"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"wp/internal/controllers"
)

func SetupRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)

	chatCtrl, err := controllers.NewChatController()
	if err != nil {
		log.Fatalf("Servis başlatılamadı: %v", err)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/chat", chatCtrl.Handle)
	})
	return r
}
