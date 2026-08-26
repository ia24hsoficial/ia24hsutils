# ia24hsutils

Microserviço utilitário para operações, automações pontuais e manutenção do Kanban/Chatwoot da plataforma **IA24hs**. O serviço integra-se diretamente à base PostgreSQL via `supply_chatwoot` para carregar e atualizar contas e tokens de acesso dinamicamente.

---

## ⚙️ Variáveis de Ambiente

| Variável | Descrição | Padrão | Obrigatório |
| :--- | :--- | :--- | :---: |
| `PORT` | Porta onde o servidor HTTP será iniciado | `8081` | Não |
| `DATABASE_URL` | String de conexão com o banco PostgreSQL | - | **Sim** |
| `CHATWOOT_URL` | URL base da plataforma Chatwoot | `https://plataforma.ia24hs.com.br` | Não |
| `CHATWOOT_ACCOUNTS_REFRESH_INTERVAL` | Intervalo de atualização do cache de contas em background | `5m` | Não |
| `CHATWOOT_ACCOUNTS_REFRESH_ENABLED` | Habilita/desabilita o refresh periódico das contas | `true` | Não |

---

## 🚀 Como Executar

### 1. Pré-requisitos
- Go 1.24+
- Acesso ao banco de dados PostgreSQL do Chatwoot/Management

### 2. Rodar localmente
```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5433/management?sslmode=disable"
export CHATWOOT_URL="https://plataforma.ia24hs.com.br"
export PORT="8081"

go run cmd/app/main.go
```

### 3. Rodar Testes
```bash
go test -v ./...
```

---

## 📚 Endpoints & Ferramentas (Usecases)

### 1. Healthcheck
- **Método**: `GET`
- **Rota**: `/health`
- **Resposta**:
  ```json
  {
    "status": "healthy"
  }
  ```

---

### 2. Adicionar Label aos Cards de um Estágio
Atualiza as labels das conversas de todos os cards pertencentes a um determinado estágio de um funil no Kanban. O serviço obtém as labels atuais de cada conversa vinculada ao card, acrescenta a nova label informada (evitando duplicidades) e sincroniza via `supply_chatwoot`.

- **Método**: `POST`
- **Rota**: `/api/v1/labels-cards`

#### Payload de Entrada (`body` JSON):
```json
{
  "accountId": 1,
  "funnelId": 2,
  "stageId": 4,
  "labelName": "moto",
  "count": 10
}
```

| Campo | Tipo | Descrição | Obrigatório |
| :--- | :--- | :--- | :---: |
| `accountId` | `int` ou `string` | ID da conta no Chatwoot | **Sim** |
| `funnelId` | `int` ou `string` | ID do Funil Kanban | **Sim** |
| `stageId` | `int` ou `string` | ID do Estágio no Funil Kanban | **Sim** |
| `labelName` | `string` | Nome da label a ser adicionada | **Sim** |
| `count` | `int` ou `string` | Quantidade máxima de cards a serem tratados (ao atingir, encerra) | Não |

#### Exemplo de Resposta de Sucesso (`200 OK`):
```json
{
  "success": true,
  "data": {
    "totalCardsFound": 2,
    "totalCardsProcessed": 2,
    "updatedConversations": 1,
    "alreadyPresent": 0,
    "skippedCards": 1,
    "failedUpdates": 0,
    "results": [
      {
        "cardId": 12941,
        "status": "skipped",
        "error": "card has no associated conversation"
      },
      {
        "cardId": 12946,
        "conversationId": 368,
        "status": "updated",
        "previousLabels": ["caminhão"],
        "updatedLabels": ["caminhão", "moto"]
      }
    ]
  }
}
```

---

### 3. Excluir Cards por Label
Remove do Kanban do Chatwoot (`DELETE /api/v1/accounts/{accountId}/kanban/cards/{cardId}`) todos os cards do estágio especificado que possuam a label informada.

- **Método**: `POST`
- **Rota**: `/api/v1/delete_cards` (ou `/api/v1/delete-cards`)

#### Payload de Entrada (`body` JSON):
```json
{
  "accountId": 1,
  "funnelId": 2,
  "stageId": 4,
  "labelName": "moto",
  "count": 10
}
```

| Campo | Tipo | Descrição | Obrigatório |
| :--- | :--- | :--- | :---: |
| `accountId` | `int` ou `string` | ID da conta no Chatwoot | **Sim** |
| `funnelId` | `int` ou `string` | ID do Funil Kanban | **Sim** |
| `stageId` | `int` ou `string` | ID do Estágio no Funil Kanban | **Sim** |
| `labelName` | `string` | Nome da label dos cards que devem ser excluídos | **Sim** |
| `count` | `int` ou `string` | Quantidade máxima de cards a serem tratados | Não |

#### Exemplo de Resposta de Sucesso (`200 OK`):
```json
{
  "success": true,
  "data": {
    "totalCardsFound": 5,
    "totalCardsProcessed": 2,
    "deletedCards": 2,
    "skippedCards": 0,
    "failedDeletions": 0,
    "results": [
      {
        "cardId": 12946,
        "conversationId": 368,
        "status": "deleted"
      }
    ]
  }
}
```

---

## 🧪 Testes no Bruno App

Uma coleção pré-configurada para o [Bruno](https://www.usebruno.com/) está disponível na pasta [`tests/brunoapp/ia24hsutils`](file:///home/bruno/go/src/ia24hsutils/tests/brunoapp/ia24hsutils):
- `labels-cards.bru`: Teste de adição de labels a cards de um estágio.
- `delete-cards.bru`: Teste de exclusão de cards por label.
