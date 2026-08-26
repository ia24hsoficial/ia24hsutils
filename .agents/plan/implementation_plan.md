# Plano de Implementação: ia24hsutils

Este projeto tem o objetivo de prover funções pontuais de resolução de problemas, utilizando a mesma base de acesso às contas (via banco de dados PostgreSQL) que o `webhook_receiver`. O acionamento dessas funções se dará via HTTP.

## User Review Required

> [!IMPORTANT]
> - O `supply_chatwoot` parece ser um módulo local no `webhook_receiver` (`replace github.com/aibotforproject/supply_chatwoot => ../supply_chatwoot`). Iremos adicionar o mesmo `replace` no `go.mod` do projeto atual para garantir que o build funcione com a sua estrutura de pastas local?
> - Este projeto vai precisar de outras dependências que constam no `webhook_receiver`? (ex: `redis`, `rabbitmq`, `metrics`). No momento focaremos apenas no servidor HTTP e no banco Postgres via `supply_chatwoot`.

## Open Questions

- Como você quer nomear as rotas web (http) que farão as resoluções pontuais de problemas?
- Quer utilizar alguma porta HTTP específica padrão para esse serviço? (Ex: 8081).

## Proposed Changes

### go.mod

Adicionaremos as dependências de roteamento web (`chi/v5`) e a dependência do `supply_chatwoot` (junto de seu respectivo `replace` para o diretório local).

### Componentes Internos e Configuração

Serão criadas as seguintes estruturas espelhando as práticas do `webhook_receiver`:

#### [NEW] `internal/infra/config/config.go`
Responsável por carregar variáveis de ambiente essenciais (ex: `DATABASE_URL`, `PORT`, `CHATWOOT_ACCOUNTS_REFRESH_INTERVAL`).

#### [NEW] `internal/infra/chatwoot/bootstrap.go`
Módulo responsável por importar `github.com/aibotforproject/supply_chatwoot/pkg/infra/postgres` e inicializar o factory de contas utilizando o PostgreSQL, garantindo que tenhamos acesso aos mesmos dados do Chatwoot utilizados pelo webhook.

#### [NEW] `internal/infra/http/server.go`
Servidor HTTP baseando-se no `go-chi/chi`. Ele possuirá a estrutura de inicialização (`Start`, `Shutdown`), middlewares iniciais (logging, recovery) e um router limpo para as futuras funções de resolução.

### Entrypoint

#### [NEW] `cmd/app/main.go`
O ponto de entrada do sistema. Fará o parse da configuração, chamará o `bootstrap.go` do Chatwoot (cuidando do banco de dados e de atualizações via cache) e inicializará o `Server` HTTP, escutando a porta e implementando graceful shutdown.

## Verification Plan

### Automated Tests
- `go build ./cmd/app/...` para atestar que não há quebras de compilação.
- `go mod tidy` para garantir consistência das dependências.

### Manual Verification
- O usuário deve definir as variáveis de ambiente necessárias (como `DATABASE_URL`), rodar a aplicação localmente com `go run cmd/app/main.go` e certificar-se de que o servidor sobe sem erros, confirmando o carregamento dos accounts via `supply_chatwoot` e respondendo a um `/health` inicial.
