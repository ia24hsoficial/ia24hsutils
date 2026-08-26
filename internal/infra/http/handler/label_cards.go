package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/ia24hsoficial/ia24hsutils/internal/application/usecase"
)

type LabelCardsHandler struct {
	uc     *usecase.LabelCardsUseCase
	logger *slog.Logger
}

func NewLabelCardsHandler(uc *usecase.LabelCardsUseCase, logger *slog.Logger) *LabelCardsHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &LabelCardsHandler{
		uc:     uc,
		logger: logger,
	}
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

type SuccessResponse struct {
	Success bool                      `json:"success"`
	Data    *usecase.LabelCardsOutput `json:"data"`
}

func (h *LabelCardsHandler) Handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Success: false,
			Error:   "method not allowed, must be POST",
		})
		return
	}

	var input usecase.LabelCardsInput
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
		h.logger.Error("Failed to execute LabelCardsUseCase", "error", err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(SuccessResponse{
		Success: true,
		Data:    output,
	})
}
