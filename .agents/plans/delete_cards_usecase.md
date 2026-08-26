# Plano de Implementação: Use Case e Endpoint `/delete_cards`

Este plano detalha a criação do caso de uso e endpoint `POST /api/v1/delete_cards` para exclusão de cards no Kanban do Chatwoot que contenham a label informada.

---

## 1. Entrada (Payload JSON)

Mesma estrutura de entrada:
```json
{
  "accountId": 1,
  "funnelId": 2,
  "stageId": 4,
  "labelName": "nome-da-label",
  "count": 10
}
```

---

## 2. Caso de Uso `DeleteCardsUseCase`

### Localização: `internal/application/usecase/delete_cards.go`

### Fluxo de Execução:
1. **Validação do Payload**:
   - `accountId > 0`, `funnelId > 0`, `stageId > 0`, `labelName` não vazio.
2. **Recuperação da Conta**:
   - Obtém a conta via `factory.GetAccountByAccountID` / `factory.GetAccountByID`.
3. **Consulta ao Funil Kanban**:
   - `GET {CHATWOOT_URL}/api/v1/accounts/{accountId}/kanban/funnels/{funnelId}` com header `api_access_token`.
4. **Filtro e Exclusão dos Cards**:
   - Localiza o `stageId`.
   - Itera pelos cards (respeitando o limite `count` se definido):
     - Verifica se o card/conversa possui a label `labelName` (comparação case-insensitive).
     - Se possuir:
       - Executa `DELETE {CHATWOOT_URL}/api/v1/accounts/{accountId}/kanban/cards/{cardId}` com `api_access_token`.
       - Registra no resultado como `"deleted"`.
     - Se não possuir a label:
       - Registra como `"skipped"` (label não presente).
5. **Retorno**:
   - `totalCardsFound`, `totalCardsProcessed`, `deletedCards`, `skippedCards`, `failedDeletions`, e lista detalhada `results`.

---

## 3. Camada HTTP & Rota

### Localização: `internal/infra/http/handler/delete_cards.go` e `internal/infra/http/server.go`

- Registrar `POST /api/v1/delete_cards` (e alias `POST /api/v1/delete-cards`).

---

## 4. Testes e Bruno Collection

- **Testes Unitários**: `internal/application/usecase/delete_cards_test.go` e `internal/infra/http/handler/delete_cards_test.go`.
- **Coleção Bruno**: `tests/brunoapp/ia24hsutils/delete-cards.bru`.
- **Plano em Disco**: `.agents/plans/delete_cards_usecase.md`.

---

## Verificação

1. `go test -v ./...`
2. `go build ./...`
