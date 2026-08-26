package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aibotforproject/supply_chatwoot/pkg/domain/account"
	"github.com/aibotforproject/supply_chatwoot/pkg/domain/factory"
	"github.com/ia24hsoficial/ia24hsutils/internal/application/usecase"
)

func TestDeleteCardsHandler_Success(t *testing.T) {
	mockChatwoot := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/kanban/funnels/2":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id": 2,
					"stages": []map[string]any{
						{
							"id": 4,
							"cards": []map[string]any{
								{
									"id":              12946,
									"stage_id":        4,
									"conversation_id": 174908,
									"conversation": map[string]any{
										"id":         174908,
										"display_id": 368,
										"labels":     []string{"moto"},
									},
								},
							},
						},
					},
				},
			})
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/accounts/1/kanban/cards/"):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockChatwoot.Close()

	factory.ChatwootAccounts["1"] = &account.ChatwootAccount{
		ID:      "1",
		Account: "1",
		APIKey:  "test-api-key",
		URLBase: mockChatwoot.URL,
	}

	uc := usecase.NewDeleteCardsUseCase(mockChatwoot.URL, mockChatwoot.Client(), nil)
	h := NewDeleteCardsHandler(uc, nil)

	body, _ := json.Marshal(map[string]any{
		"accountId": 1,
		"funnelId":  2,
		"stageId":   4,
		"labelName": "moto",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/delete_cards", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.Handle(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res DeleteCardsSuccessResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !res.Success {
		t.Errorf("expected success true, got false")
	}
	if res.Data == nil || res.Data.DeletedCards != 1 {
		t.Errorf("expected 1 deleted card, got %v", res.Data)
	}
}

func TestDeleteCardsHandler_InvalidMethod(t *testing.T) {
	uc := usecase.NewDeleteCardsUseCase("https://test.local", nil, nil)
	h := NewDeleteCardsHandler(uc, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/delete_cards", nil)
	rec := httptest.NewRecorder()

	h.Handle(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", rec.Code)
	}
}

func TestDeleteCardsHandler_InvalidJSON(t *testing.T) {
	uc := usecase.NewDeleteCardsUseCase("https://test.local", nil, nil)
	h := NewDeleteCardsHandler(uc, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/delete_cards", bytes.NewReader([]byte("{invalid-json")))
	rec := httptest.NewRecorder()

	h.Handle(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
