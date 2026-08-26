package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/ia24hsoficial/ia24hsutils/internal/application/usecase"
	"github.com/ia24hsoficial/ia24hsutils/internal/infra/config"
	"github.com/ia24hsoficial/ia24hsutils/internal/infra/http/handler"
)

type Server struct {
	router *chi.Mux
	logger *slog.Logger
	cfg    *config.Config
}

func NewServer(cfg *config.Config, logger *slog.Logger) *Server {
	s := &Server{
		router: chi.NewRouter(),
		logger: logger,
		cfg:    cfg,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.Use(chimiddleware.Logger)
	s.router.Use(chimiddleware.Recoverer)
	s.router.Use(chimiddleware.RequestID)

	s.router.Get("/health", s.handleHealth)

	// Usecase: Label Cards
	labelCardsUC := usecase.NewLabelCardsUseCase(s.cfg.ChatwootURL, nil, s.logger)
	labelCardsHandler := handler.NewLabelCardsHandler(labelCardsUC, s.logger)

	// Usecase: Delete Cards
	deleteCardsUC := usecase.NewDeleteCardsUseCase(s.cfg.ChatwootURL, nil, s.logger)
	deleteCardsHandler := handler.NewDeleteCardsHandler(deleteCardsUC, s.logger)

	s.router.Route("/api/v1", func(r chi.Router) {
		r.Post("/labels-cards", labelCardsHandler.Handle)
		r.Post("/delete-cards", deleteCardsHandler.Handle)
	})
}

func (s *Server) Start(port string) error {
	s.logger.Info("starting server", "port", port)
	return http.ListenAndServe(":"+port, s.router)
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down server")
	return nil
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}
