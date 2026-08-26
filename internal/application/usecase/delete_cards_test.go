package usecase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aibotforproject/supply_chatwoot/pkg/domain/account"
	"github.com/aibotforproject/supply_chatwoot/pkg/domain/factory"
)

func setupMockDeleteChatwootServer(t *testing.T) (*httptest.Server, *int32) {
	var deleteCount int32

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/1/kanban/funnels/2":
			if r.Header.Get("api_access_token") != "test-api-key" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id":   2,
					"name": "Geral",
					"stages": []map[string]any{
						{
							"id":   4,
							"name": "Inicio",
							"cards": []map[string]any{
								{
									"id":              12941,
									"stage_id":        4,
									"conversation_id": nil,
									"contact_id":      26,
									"custom_name":     "cleia freitas2009",
								},
								{
									"id":              12946,
									"stage_id":        4,
									"conversation_id": 174908,
									"contact_id":      13837,
									"conversation": map[string]any{
										"id":         174908,
										"display_id": 368,
										"status":     "open",
										"labels": []string{
											"caminhão",
											"moto",
										},
									},
								},
								{
									"id":              12947,
									"stage_id":        4,
									"conversation_id": 174909,
									"contact_id":      13838,
									"conversation": map[string]any{
										"id":         174909,
										"display_id": 369,
										"status":     "open",
										"labels": []string{
											"carro",
										},
									},
								},
							},
						},
					},
				},
			})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/accounts/1/kanban/cards/"):
			if r.Header.Get("api_access_token") != "test-api-key" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			atomic.AddInt32(&deleteCount, 1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
			})

		default:
			http.NotFound(w, r)
		}
	})

	server := httptest.NewServer(handler)
	return server, &deleteCount
}

func TestDeleteCardsUseCase_Execute_Success(t *testing.T) {
	server, deleteCount := setupMockDeleteChatwootServer(t)
	defer server.Close()

	factory.ChatwootAccounts["1"] = &account.ChatwootAccount{
		ID:      "1",
		Account: "1",
		APIKey:  "test-api-key",
		URLBase: server.URL,
	}

	uc := NewDeleteCardsUseCase(server.URL, server.Client(), nil)

	input := DeleteCardsInput{
		AccountID: 1,
		FunnelID:  2,
		StageID:   4,
		LabelName: "moto",
	}

	output, err := uc.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if output.TotalCardsFound != 3 {
		t.Errorf("expected 3 cards found, got %d", output.TotalCardsFound)
	}
	if output.DeletedCards != 1 {
		t.Errorf("expected 1 card deleted, got %d", output.DeletedCards)
	}
	if output.SkippedCards != 2 {
		t.Errorf("expected 2 cards skipped, got %d", output.SkippedCards)
	}
	if atomic.LoadInt32(deleteCount) != 1 {
		t.Errorf("expected 1 delete request sent to Chatwoot, got %d", atomic.LoadInt32(deleteCount))
	}
}

func TestDeleteCardsUseCase_Execute_WithCount(t *testing.T) {
	server, deleteCount := setupMockDeleteChatwootServer(t)
	defer server.Close()

	factory.ChatwootAccounts["1"] = &account.ChatwootAccount{
		ID:      "1",
		Account: "1",
		APIKey:  "test-api-key",
		URLBase: server.URL,
	}

	uc := NewDeleteCardsUseCase(server.URL, server.Client(), nil)

	input := DeleteCardsInput{
		AccountID: 1,
		FunnelID:  2,
		StageID:   4,
		LabelName: "moto",
		Count:     1,
	}

	output, err := uc.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if output.TotalCardsProcessed != 1 {
		t.Errorf("expected exactly 1 card processed, got %d", output.TotalCardsProcessed)
	}
	// Card 12941 has no label "moto", so it is skipped.
	if output.SkippedCards != 1 {
		t.Errorf("expected 1 card skipped, got %d", output.SkippedCards)
	}
	if output.DeletedCards != 0 {
		t.Errorf("expected 0 cards deleted, got %d", output.DeletedCards)
	}
	if atomic.LoadInt32(deleteCount) != 0 {
		t.Errorf("expected 0 delete calls, got %d", atomic.LoadInt32(deleteCount))
	}
}

func TestDeleteCardsUseCase_ValidationErrors(t *testing.T) {
	uc := NewDeleteCardsUseCase("https://test.local", nil, nil)

	tests := []struct {
		name  string
		input DeleteCardsInput
	}{
		{
			name: "missing accountId",
			input: DeleteCardsInput{
				AccountID: 0,
				FunnelID:  2,
				StageID:   4,
				LabelName: "moto",
			},
		},
		{
			name: "missing funnelId",
			input: DeleteCardsInput{
				AccountID: 1,
				FunnelID:  0,
				StageID:   4,
				LabelName: "moto",
			},
		},
		{
			name: "missing stageId",
			input: DeleteCardsInput{
				AccountID: 1,
				FunnelID:  2,
				StageID:   0,
				LabelName: "moto",
			},
		},
		{
			name: "empty labelName",
			input: DeleteCardsInput{
				AccountID: 1,
				FunnelID:  2,
				StageID:   4,
				LabelName: "   ",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := uc.Execute(context.Background(), tc.input)
			if err == nil {
				t.Errorf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}
