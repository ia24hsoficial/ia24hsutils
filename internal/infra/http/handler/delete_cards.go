package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/ia24hsoficial/ia24hsutils/internal/application/usecase"
)

type DeleteCardsHandler struct {
	uc     *usecase.DeleteCardsUseCase
	logger *slog.Logger
}

func NewDeleteCardsHandler(uc *usecase.DeleteCardsUseCase, logger *slog.Logger) *DeleteCardsHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &DeleteCardsHandler{
		uc:     uc,
		logger: logger,
	}
}

type DeleteCardsSuccessResponse struct {
	Success bool                       `json:"success"`
	Data    *usecase.DeleteCardsOutput `json:"data"`
}

func (h *DeleteCardsHandler) Handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Success: false,
			Error:   "method not allowed, must be POST",
		})
		return
	}

	var input usecase.DeleteCardsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Success: false,
			Error:   "invalid JSON payload: " + err.Error(),
		})
		return
	}

	output, err := h.uc.Execute(r.Context(), input)
	if err != nil {
		h.logger.Error("Failed to execute DeleteCardsUseCase", "error", err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(DeleteCardsSuccessResponse{
		Success: true,
		Data:    output,
	})
}
