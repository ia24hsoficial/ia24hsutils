package usecase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aibotforproject/supply_chatwoot/pkg/domain/account"
	"github.com/aibotforproject/supply_chatwoot/pkg/domain/factory"
)

func setupMockChatwootServer(t *testing.T) (*httptest.Server, *[]string) {
	var postedLabels []string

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
											"caminhão",
										},
									},
								},
							},
						},
					},
				},
			})

		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/v1/accounts/1/conversations/"):
			if r.Header.Get("api_access_token") != "test-api-key" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			var body struct {
				Labels []string `json:"labels"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			postedLabels = body.Labels

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"payload": body.Labels,
			})

		default:
			http.NotFound(w, r)
		}
	})

	server := httptest.NewServer(handler)
	return server, &postedLabels
}

func TestLabelCardsUseCase_Execute_Success(t *testing.T) {
	server, postedLabels := setupMockChatwootServer(t)
	defer server.Close()

	// Register test account in supply_chatwoot factory
	factory.ChatwootAccounts["1"] = &account.ChatwootAccount{
		ID:      "1",
		Account: "1",
		APIKey:  "test-api-key",
		URLBase: server.URL,
	}

	uc := NewLabelCardsUseCase(server.URL, server.Client(), nil)

	input := LabelCardsInput{
		AccountID: 1,
		FunnelID:  2,
		StageID:   4,
		LabelName: "carro",
	}

	output, err := uc.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if output.TotalCardsFound != 3 {
		t.Errorf("expected 3 cards found, got %d", output.TotalCardsFound)
	}
	if output.UpdatedConversations != 2 {
		t.Errorf("expected 2 conversations updated, got %d", output.UpdatedConversations)
	}
	if output.SkippedCards != 1 {
		t.Errorf("expected 1 card skipped, got %d", output.SkippedCards)
	}
	if output.AlreadyPresent != 0 {
		t.Errorf("expected 0 already present, got %d", output.AlreadyPresent)
	}

	if len(*postedLabels) == 0 {
		t.Fatalf("expected posted labels, got empty")
	}
}

func TestLabelCardsUseCase_Execute_WithCount(t *testing.T) {
	server, _ := setupMockChatwootServer(t)
	defer server.Close()

	factory.ChatwootAccounts["1"] = &account.ChatwootAccount{
		ID:      "1",
		Account: "1",
		APIKey:  "test-api-key",
		URLBase: server.URL,
	}

	uc := NewLabelCardsUseCase(server.URL, server.Client(), nil)

	// Stage has 3 cards total. With Count: 2, it should process only 2 cards.
	input := LabelCardsInput{
		AccountID: 1,
		FunnelID:  2,
		StageID:   4,
		LabelName: "carro",
		Count:     2,
	}

	output, err := uc.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if output.TotalCardsFound != 3 {
		t.Errorf("expected 3 cards found in total, got %d", output.TotalCardsFound)
	}
	if output.TotalCardsProcessed != 2 {
		t.Errorf("expected exactly 2 cards processed with count=2, got %d", output.TotalCardsProcessed)
	}
}

func TestLabelCardsUseCase_Execute_LabelAlreadyPresent(t *testing.T) {
	server, _ := setupMockChatwootServer(t)
	defer server.Close()

	factory.ChatwootAccounts["1"] = &account.ChatwootAccount{
		ID:      "1",
		Account: "1",
		APIKey:  "test-api-key",
		URLBase: server.URL,
	}

	uc := NewLabelCardsUseCase(server.URL, server.Client(), nil)

	// "moto" is already present in conversation 368
	input := LabelCardsInput{
		AccountID: 1,
		FunnelID:  2,
		StageID:   4,
		LabelName: "moto",
		Count:     2,
	}

	output, err := uc.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if output.AlreadyPresent != 1 {
		t.Errorf("expected 1 already present, got %d", output.AlreadyPresent)
	}
}

func TestLabelCardsUseCase_ValidationErrors(t *testing.T) {
	uc := NewLabelCardsUseCase("https://test.local", nil, nil)

	tests := []struct {
		name  string
		input LabelCardsInput
	}{
		{
			name: "missing accountId",
			input: LabelCardsInput{
				AccountID: 0,
				FunnelID:  2,
				StageID:   4,
				LabelName: "test",
			},
		},
		{
			name: "missing funnelId",
			input: LabelCardsInput{
				AccountID: 1,
				FunnelID:  0,
				StageID:   4,
				LabelName: "test",
			},
		},
		{
			name: "missing stageId",
			input: LabelCardsInput{
				AccountID: 1,
				FunnelID:  2,
				StageID:   0,
				LabelName: "test",
			},
		},
		{
			name: "empty labelName",
			input: LabelCardsInput{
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
