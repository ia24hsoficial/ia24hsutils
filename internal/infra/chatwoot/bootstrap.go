package chatwoot

import (
	"context"
	"log/slog"

	"github.com/aibotforproject/supply_chatwoot/pkg/infra/postgres"
	"github.com/ia24hsoficial/ia24hsutils/internal/infra/config"
)

// Bootstrap loads Chatwoot accounts from PostgreSQL (GORM + cache) into supply_chatwoot factory.
// parentCtx must be cancelable — cleanup cancels refresh and closes the DB (see main).
func Bootstrap(parentCtx context.Context, cfg *config.Config, logger *slog.Logger) (cleanup func(), err error) {
	return postgres.BootstrapFactory(parentCtx, postgres.BootstrapConfig{
		DSN:             cfg.DatabaseURL,
		RefreshEnabled:  cfg.ChatwootAccountsRefreshEnabled,
		RefreshInterval: cfg.ChatwootAccountsRefreshInterval,
		Logger:          logger,
	})
}
