# Plano de Implementação: Use Case `api/v1/labels-cards` e Configuração `CHATWOOT_URL`

Este plano detalha a criação da primeira ferramenta (tool / usecase) no sistema: `POST /api/v1/labels-cards`.
A ferramenta recebe um payload com `accountId`, `funnelId`, `stageId` e `labelName`, consulta o funil Kanban no Chatwoot para obter os cards daquele estágio e atualiza as labels das conversas associadas usando o método `EditLabels` do `supply_chatwoot`.

---

## 1. Variável de Ambiente `CHATWOOT_URL`

- Adicionar `ChatwootURL` na struct `Config` em `internal/infra/config/config.go`.
- Ler a variável `CHATWOOT_URL` do ambiente, com valor padrão `https://plataforma.ia24hs.com.br`.

---

## 2. Estrutura do Use Case `LabelCards`

### Localização: `internal/application/usecase/label_cards.go`

### Entrada (Payload JSON):
```json
{
  "accountId": 1,
  "funnelId": 2,
  "stageId": 4,
  "labelName": "urgente",
  "count": 10
}
```

### Modelos / Tipos:
- `LabelCardsInput`: Struct com `AccountID`, `FunnelID`, `StageID` (suportando inteiros/strings serializados em JSON) e `LabelName string`.
- `LabelCardsOutput`: Resumo da execução (ex: `TotalCards`, `UpdatedConversations`, `SkippedCards`, `Errors`).
- Estruturas de mapeamento do JSON retornado pelo endpoint Kanban do Chatwoot (`FunnelResponse`, `Stage`, `Card`, `Conversation`).

### Fluxo de Execução:
1. **Recuperação da Conta no `supply_chatwoot`**:
   - Utilizar `factory.GetAccountByAccountID(fmt.Sprint(input.AccountID))` para obter o `*account.ChatwootAccount` autenticado (que contém o `APIKey`).
   - Validar se a conta existe e possui `APIKey` configurada.
2. **Consulta ao Funil Kanban no Chatwoot**:
   - Executar `GET {CHATWOOT_URL}/api/v1/accounts/{accountId}/kanban/funnels/{funnelId}`
   - Header obrigatório: `api_access_token: {account.APIKey}` e `Content-Type: application/json`.
   - Realizar parse do retorno JSON.
3. **Processamento dos Cards do `stageId`**:
   - Localizar no array `stages` o estágio correspondente ao `stageId` informado.
   - Iterar por todos os `cards` desse estágio:
     - Identificar a conversa vinculada ao card (`card.Conversation.ID` ou `card.ConversationID`).
     - Se não possuir conversa vinculada, contabilizar como `skipped`.
     - Se possuir conversa:
       - Obter as labels atuais (`card.Conversation.Labels`).
       - Verificar se a label fornecida (`labelName`) já existe na lista.
       - Se não existir, adicionar `labelName` ao slice de labels.
       - Invocar `account.EditLabels(ctx, fmt.Sprint(conversationID), labels)`.
4. **Retorno**:
   - Devolver `LabelCardsOutput` com o sumário de processamento.

---

## 3. Rota HTTP e Handler

### Localização: `internal/infra/http/handler/label_cards.go` e `internal/infra/http/server.go`

- Criar handler HTTP responsável por:
  - Fazer bind e validação dos parâmetros de entrada (`accountId`, `funnelId`, `stageId`, `labelName`).
  - Chamar o usecase `LabelCardsUseCase`.
  - Retornar o status HTTP e JSON de resposta correspondente.
- Registrar a rota no router do Chi: `POST /api/v1/labels-cards`.

---

## 4. Testes e Bruno Collection

- **Testes Unitários**: Criar `internal/application/usecase/label_cards_test.go` simulando a resposta da API do Chatwoot e testando a lógica de mesclagem e atualização de labels.
- **Coleção Bruno**: Criar arquivo `tests/brunoapp/ia24hsutils/labels-cards.bru` com payload de exemplo para testes manuais.

---

## Verificação e Execução

1. Executar `go build ./...` para validação de compilação.
2. Executar `go test -v ./...` para rodar a suíte de testes.
3. Iniciar o servidor e testar a requisição com Bruno ou curl.
