package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aibotforproject/supply_chatwoot/pkg/domain/account"
	"github.com/aibotforproject/supply_chatwoot/pkg/domain/factory"
)

// FlexInt handles JSON numbers that may be passed as either integers or strings.
type FlexInt int64

func (fi *FlexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "" || s == "null" {
		*fi = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid integer: %s", s)
	}
	*fi = FlexInt(n)
	return nil
}

func (fi FlexInt) Int64() int64 {
	return int64(fi)
}

func (fi FlexInt) String() string {
	return strconv.FormatInt(int64(fi), 10)
}

// LabelCardsInput represents the request payload for adding a label to cards in a stage.
type LabelCardsInput struct {
	AccountID FlexInt `json:"accountId"`
	FunnelID  FlexInt `json:"funnelId"`
	StageID   FlexInt `json:"stageId"`
	LabelName string  `json:"labelName"`
	Count     FlexInt `json:"count,omitempty"`
}

// CardProcessingResult holds the outcome of processing an individual card.
type CardProcessingResult struct {
	CardID         int64    `json:"cardId"`
	ConversationID *int64   `json:"conversationId,omitempty"`
	Status         string   `json:"status"` // "updated", "already_present", "skipped", "error"
	PreviousLabels []string `json:"previousLabels,omitempty"`
	UpdatedLabels  []string `json:"updatedLabels,omitempty"`
	Error          string   `json:"error,omitempty"`
}

// LabelCardsOutput represents the response summary of the label-cards operation.
type LabelCardsOutput struct {
	TotalCardsFound      int                    `json:"totalCardsFound"`
	TotalCardsProcessed  int                    `json:"totalCardsProcessed"`
	UpdatedConversations int                    `json:"updatedConversations"`
	AlreadyPresent       int                    `json:"alreadyPresent"`
	SkippedCards         int                    `json:"skippedCards"`
	FailedUpdates        int                    `json:"failedUpdates"`
	Results              []CardProcessingResult `json:"results"`
}

// FunnelAPIResponse matches the JSON structure returned by Chatwoot Kanban API.
type FunnelAPIResponse struct {
	Data FunnelData `json:"data"`
}

type FunnelData struct {
	ID     int64         `json:"id"`
	Name   string        `json:"name"`
	Stages []FunnelStage `json:"stages"`
}

type FunnelStage struct {
	ID    int64        `json:"id"`
	Name  string       `json:"name"`
	Cards []FunnelCard `json:"cards"`
}

type FunnelCard struct {
	ID             int64             `json:"id"`
	StageID        int64             `json:"stage_id"`
	ConversationID *int64            `json:"conversation_id"`
	ContactID      *int64            `json:"contact_id"`
	CustomName     *string           `json:"custom_name"`
	Conversation   *CardConversation `json:"conversation"`
}

type CardConversation struct {
	ID        int64    `json:"id"`
	DisplayID int64    `json:"display_id"`
	Status    string   `json:"status"`
	Labels    []string `json:"labels"`
}

// LabelCardsUseCase encapsulates the business logic for updating cards labels in a funnel stage.
type LabelCardsUseCase struct {
	chatwootURL string
	httpClient  *http.Client
	logger      *slog.Logger
}

// NewLabelCardsUseCase creates a new instance of LabelCardsUseCase.
func NewLabelCardsUseCase(chatwootURL string, httpClient *http.Client, logger *slog.Logger) *LabelCardsUseCase {
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &LabelCardsUseCase{
		chatwootURL: strings.TrimRight(chatwootURL, "/"),
		httpClient:  httpClient,
		logger:      logger,
	}
}

// Execute performs the kanban cards retrieval and labels updating.
func (uc *LabelCardsUseCase) Execute(ctx context.Context, input LabelCardsInput) (*LabelCardsOutput, error) {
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

	output := &LabelCardsOutput{
		TotalCardsFound: len(targetStage.Cards),
		Results:         make([]CardProcessingResult, 0, len(targetStage.Cards)),
	}

	// 4. Iterate over stage cards and update labels
	for _, card := range targetStage.Cards {
		if input.Count > 0 && output.TotalCardsProcessed >= int(input.Count.Int64()) {
			break
		}
		output.TotalCardsProcessed++

		// Check conversation ID
		var convID int64
		var currentLabels []string

		if card.Conversation != nil && card.Conversation.ID > 0 {
			convID = card.Conversation.DisplayID //card.Conversation.ID
			currentLabels = card.Conversation.Labels
			// } else if card.ConversationID != nil && *card.ConversationID > 0 {
			// 	convID = *card.Conversation.DisplayID
		}

		if convID == 0 {
			output.SkippedCards++
			output.Results = append(output.Results, CardProcessingResult{
				CardID: card.ID,
				Status: "skipped",
				Error:  "card has no associated conversation",
			})
			continue
		}

		// Check if label already exists
		labelExists := false
		for _, lbl := range currentLabels {
			if strings.EqualFold(lbl, input.LabelName) {
				labelExists = true
				break
			}
		}

		if labelExists {
			output.AlreadyPresent++
			output.Results = append(output.Results, CardProcessingResult{
				CardID:         card.ID,
				ConversationID: &convID,
				Status:         "already_present",
				PreviousLabels: currentLabels,
				UpdatedLabels:  currentLabels,
			})
			continue
		}

		// Prepare new label list
		updatedLabels := make([]string, len(currentLabels), len(currentLabels)+1)
		copy(updatedLabels, currentLabels)
		updatedLabels = append(updatedLabels, input.LabelName)

		// Call EditLabels via supply_chatwoot
		_, editErr := chatwootAccount.EditLabels(ctx, strconv.FormatInt(convID, 10), updatedLabels)
		if editErr != nil {
			output.FailedUpdates++
			uc.logger.Error("Failed to update labels for conversation", "conversationId", convID, "cardId", card.ID, "error", editErr)
			output.Results = append(output.Results, CardProcessingResult{
				CardID:         card.ID,
				ConversationID: &convID,
				Status:         "error",
				PreviousLabels: currentLabels,
				Error:          editErr.Error(),
			})
			continue
		}

		output.UpdatedConversations++
		output.Results = append(output.Results, CardProcessingResult{
			CardID:         card.ID,
			ConversationID: &convID,
			Status:         "updated",
			PreviousLabels: currentLabels,
			UpdatedLabels:  updatedLabels,
		})
	}

	uc.logger.Info("Finished processing label-cards",
		"accountId", input.AccountID,
		"funnelId", input.FunnelID,
		"stageId", input.StageID,
		"labelName", input.LabelName,
		"totalCardsFound", output.TotalCardsFound,
		"updatedConversations", output.UpdatedConversations,
		"alreadyPresent", output.AlreadyPresent,
		"skippedCards", output.SkippedCards,
		"failedUpdates", output.FailedUpdates,
	)

	return output, nil
}

func (uc *LabelCardsUseCase) getChatwootAccount(accountID string) (*account.ChatwootAccount, error) {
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

func (uc *LabelCardsUseCase) fetchFunnel(ctx context.Context, acc *account.ChatwootAccount, accountID, funnelID string) (*FunnelData, error) {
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
