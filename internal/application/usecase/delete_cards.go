package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aibotforproject/supply_chatwoot/pkg/domain/account"
	"github.com/aibotforproject/supply_chatwoot/pkg/domain/factory"
)

// DeleteCardsInput represents the request payload for deleting cards in a stage by label.
type DeleteCardsInput struct {
	AccountID FlexInt `json:"accountId"`
	FunnelID  FlexInt `json:"funnelId"`
	StageID   FlexInt `json:"stageId"`
	LabelName string  `json:"labelName"`
	Count     FlexInt `json:"count,omitempty"`
}

// DeleteCardResult holds the outcome of an individual card deletion attempt.
type DeleteCardResult struct {
	CardID         int64    `json:"cardId"`
	ConversationID *int64   `json:"conversationId,omitempty"`
	Status         string   `json:"status"` // "deleted", "skipped", "error"
	Labels         []string `json:"labels,omitempty"`
	Reason         string   `json:"reason,omitempty"`
	Error          string   `json:"error,omitempty"`
}

// DeleteCardsOutput represents the summary of the delete-cards operation.
type DeleteCardsOutput struct {
	TotalCardsFound     int                `json:"totalCardsFound"`
	TotalCardsProcessed int                `json:"totalCardsProcessed"`
	DeletedCards        int                `json:"deletedCards"`
	SkippedCards        int                `json:"skippedCards"`
	FailedDeletions     int                `json:"failedDeletions"`
	Results             []DeleteCardResult `json:"results"`
}

// DeleteCardsUseCase encapsulates the business logic for deleting cards matching a label in a stage.
type DeleteCardsUseCase struct {
	chatwootURL string
	httpClient  *http.Client
	logger      *slog.Logger
}

// NewDeleteCardsUseCase creates a new instance of DeleteCardsUseCase.
func NewDeleteCardsUseCase(chatwootURL string, httpClient *http.Client, logger *slog.Logger) *DeleteCardsUseCase {
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &DeleteCardsUseCase{
		chatwootURL: strings.TrimRight(chatwootURL, "/"),
		httpClient:  httpClient,
		logger:      logger,
	}
}

// Execute performs the kanban cards retrieval and selective deletion based on the informed label.
func (uc *DeleteCardsUseCase) Execute(ctx context.Context, input DeleteCardsInput) (*DeleteCardsOutput, error) {
	if input.AccountID <= 0 {
		return nil, errors.New("accountId is required and must be greater than 0")
	}
	if input.FunnelID <= 0 {
		return nil, errors.New("funnelId is required and must be greater than 0")
	}
	if input.StageID <= 0 {
		return nil, errors.New("stageId is required and must be greater than 0")
	}
	input.LabelName = strings.TrimSpace(input.LabelName)
	if input.LabelName == "" {
		return nil, errors.New("labelName is required and cannot be empty")
	}

	// 1. Retrieve account from supply_chatwoot factory
	chatwootAccount, err := uc.getChatwootAccount(input.AccountID.String())
	if err != nil {
		uc.logger.Error("Chatwoot account not found in factory", "accountId", input.AccountID, "error", err)
		return nil, fmt.Errorf("chatwoot account %s not found: %w", input.AccountID.String(), err)
	}

	if chatwootAccount.APIKey == "" {
		return nil, fmt.Errorf("chatwoot account %s does not have an API key configured", input.AccountID.String())
	}

	// 2. Fetch Funnel from Chatwoot API
	funnelData, err := uc.fetchFunnel(ctx, chatwootAccount, input.AccountID.String(), input.FunnelID.String())
	if err != nil {
		uc.logger.Error("Failed to fetch funnel from Chatwoot", "accountId", input.AccountID, "funnelId", input.FunnelID, "error", err)
		return nil, fmt.Errorf("failed to fetch funnel %s: %w", input.FunnelID.String(), err)
	}

	// 3. Find the specified stage
	var targetStage *FunnelStage
	for i := range funnelData.Stages {
		if funnelData.Stages[i].ID == input.StageID.Int64() {
			targetStage = &funnelData.Stages[i]
			break
		}
	}

	if targetStage == nil {
		return nil, fmt.Errorf("stageId %d not found in funnel %d", input.StageID.Int64(), input.FunnelID.Int64())
	}

	output := &DeleteCardsOutput{
		TotalCardsFound: len(targetStage.Cards),
		Results:         make([]DeleteCardResult, 0, len(targetStage.Cards)),
	}

	// 4. Iterate over stage cards and delete matching ones
	for _, card := range targetStage.Cards {
		if input.Count > 0 && output.TotalCardsProcessed >= int(input.Count.Int64()) {
			break
		}
		output.TotalCardsProcessed++

		var convID *int64
		var currentLabels []string

		if card.Conversation != nil && card.Conversation.ID > 0 {
			cID := card.Conversation.DisplayID
			convID = &cID
			currentLabels = card.Conversation.Labels
		} else if card.ConversationID != nil && *card.ConversationID > 0 {
			convID = card.ConversationID
		}

		// Check if card contains the label
		hasLabel := false
		for _, lbl := range currentLabels {
			if strings.EqualFold(lbl, input.LabelName) {
				hasLabel = true
				break
			}
		}

		if !hasLabel {
			output.SkippedCards++
			output.Results = append(output.Results, DeleteCardResult{
				CardID:         card.ID,
				ConversationID: convID,
				Status:         "skipped",
				Labels:         currentLabels,
				Reason:         "label not present on card",
			})
			continue
		}

		// Delete Card via Chatwoot API
		delErr := uc.deleteCard(ctx, chatwootAccount, input.AccountID.String(), card.ID)
		if delErr != nil {
			output.FailedDeletions++
			uc.logger.Error("Failed to delete card", "cardId", card.ID, "accountId", input.AccountID, "error", delErr)
			output.Results = append(output.Results, DeleteCardResult{
				CardID:         card.ID,
				ConversationID: convID,
				Status:         "error",
				Labels:         currentLabels,
				Error:          delErr.Error(),
			})
			continue
		}

		output.DeletedCards++
		output.Results = append(output.Results, DeleteCardResult{
			CardID:         card.ID,
			ConversationID: convID,
			Status:         "deleted",
			Labels:         currentLabels,
		})
	}

	uc.logger.Info("Finished processing delete-cards",
		"accountId", input.AccountID,
		"funnelId", input.FunnelID,
		"stageId", input.StageID,
		"labelName", input.LabelName,
		"totalCardsFound", output.TotalCardsFound,
		"totalCardsProcessed", output.TotalCardsProcessed,
		"deletedCards", output.DeletedCards,
		"skippedCards", output.SkippedCards,
		"failedDeletions", output.FailedDeletions,
	)

	return output, nil
}

func (uc *DeleteCardsUseCase) getChatwootAccount(accountID string) (*account.ChatwootAccount, error) {
	var acc *account.ChatwootAccount
	if info, found := factory.GetAccountByAccountID(accountID); found && info != nil && info.ChatwootAccount != nil {
		acc = info.ChatwootAccount
	} else if a, found := factory.GetAccountByID(accountID); found && a != nil {
		acc = a
	}

	if acc == nil {
		return nil, errors.New("account not registered in chatwoot factory")
	}

	if acc.URLBase == "" && uc.chatwootURL != "" {
		acc.URLBase = uc.chatwootURL
	}
	if acc.Account == "" {
		acc.Account = accountID
	}

	return acc, nil
}

func (uc *DeleteCardsUseCase) fetchFunnel(ctx context.Context, acc *account.ChatwootAccount, accountID, funnelID string) (*FunnelData, error) {
	baseURL := uc.chatwootURL
	if baseURL == "" && acc.URLBase != "" {
		baseURL = acc.URLBase
	}
	baseURL = strings.TrimRight(baseURL, "/")

	reqURL := fmt.Sprintf("%s/api/v1/accounts/%s/kanban/funnels/%s", baseURL, accountID, funnelID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}

	req.Header.Set("api_access_token", acc.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := uc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request error: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("chatwoot api returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var apiResp FunnelAPIResponse
	if err := json.Unmarshal(bodyBytes, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode funnel json: %w (body: %s)", err, string(bodyBytes))
	}

	return &apiResp.Data, nil
}

func (uc *DeleteCardsUseCase) deleteCard(ctx context.Context, acc *account.ChatwootAccount, accountID string, cardID int64) error {
	baseURL := uc.chatwootURL
	if baseURL == "" && acc.URLBase != "" {
		baseURL = acc.URLBase
	}
	baseURL = strings.TrimRight(baseURL, "/")

	reqURL := fmt.Sprintf("%s/api/v1/accounts/%s/kanban/cards/%d", baseURL, accountID, cardID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, reqURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete card request: %w", err)
	}

	req.Header.Set("api_access_token", acc.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := uc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http delete request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("chatwoot delete card returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}
