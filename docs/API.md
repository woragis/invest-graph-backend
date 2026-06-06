# Contrato HTTP — Invest Graph API

Prefixo estável: `/v1`. JSON camelCase. Erros: `{ "code": "...", "message": "..." }`.

OpenAPI formal: `server/internal/openapi/openapi.yaml` (fase S11).

---

## Health

### `GET /health`

Liveness. Sempre 200.

```json
{ "status": "ok" }
```

### `GET /ready`

Readiness. 503 se Postgres (ou Redis, quando configurado) inacessível.

```json
{ "status": "ready", "postgres": "ok", "redis": "ok" }
```

---

## Users

### `GET /v1/users`

Lista usuários.

| Query | Tipo | Default |
|-------|------|---------|
| `profile` | `conservador` \| `moderado` \| `arrojado` | — |
| `limit` | int | 50 |
| `offset` | int | 0 |

```json
{
  "items": [
    {
      "id": "uuid",
      "displayName": "Ana Lima",
      "profile": "conservador",
      "initials": "AL",
      "avatarColor": "#7F77DD",
      "holdingCount": 3,
      "createdAt": "2026-06-06T12:00:00Z"
    }
  ],
  "total": 10,
  "limit": 50,
  "offset": 0
}
```

### `GET /v1/users/{id}`

Detalhe com holdings embutidos.

```json
{
  "id": "uuid",
  "displayName": "Ana Lima",
  "profile": "conservador",
  "initials": "AL",
  "avatarColor": "#7F77DD",
  "holdings": [
    { "ticker": "TESOURO", "name": "Tesouro IPCA+", "assetType": "renda_fixa" }
  ],
  "createdAt": "2026-06-06T12:00:00Z",
  "updatedAt": "2026-06-06T12:00:00Z"
}
```

### `POST /v1/users`

```json
{
  "displayName": "Ana Lima",
  "profile": "conservador",
  "initials": "AL",
  "avatarColor": "#7F77DD"
}
```

### `PATCH /v1/users/{id}`

Campos opcionais: `displayName`, `profile`, `initials`, `avatarColor`.

### `GET /v1/users/{id}/holdings`

```json
{
  "userId": "uuid",
  "holdings": [
    { "ticker": "TESOURO", "name": "Tesouro IPCA+", "assetType": "renda_fixa", "riskLevel": "baixo", "yieldLabel": "7%" }
  ]
}
```

### `PUT /v1/users/{id}/holdings`

Substitui carteira inteira.

```json
{
  "tickers": ["TESOURO", "CDB", "KNRI11"]
}
```

Resposta: mesmo formato de `GET .../holdings`.

---

## Assets

### `GET /v1/assets`

| Query | Tipo |
|-------|------|
| `assetType` | `acao` \| `fii` \| `renda_fixa` \| `etf` |
| `q` | busca por ticker ou nome |
| `limit`, `offset` | paginação |

### `GET /v1/assets/{ticker}`

Ticker case-insensitive na URL (`PETR4`, `petr4`).

### `POST /v1/assets`

```json
{
  "ticker": "PETR4",
  "name": "Petrobras (PETR4)",
  "assetType": "acao",
  "sector": "energia",
  "riskLevel": "alto",
  "yieldLabel": "12%"
}
```

---

## Recommendations (core)

### `GET /v1/users/{id}/recommendations`

Motor: Jaccard user-based collaborative filtering + k-NN.

| Query | Tipo | Default | Descrição |
|-------|------|---------|-----------|
| `k` | int | 4 | Vizinhos mais similares |
| `limit` | int | 5 | Top ativos recomendados |
| `minSimilarity` | float | 0 | Ignora vizinhos abaixo do limiar |

```json
{
  "userId": "uuid",
  "params": { "k": 4, "limit": 5, "minSimilarity": 0 },
  "recommendations": [
    {
      "rank": 1,
      "score": 0.73,
      "asset": {
        "ticker": "IVVB11",
        "name": "IVVB11 S&P500",
        "assetType": "etf",
        "sector": "exterior",
        "riskLevel": "médio",
        "yieldLabel": "var"
      },
      "whyUsers": [
        {
          "userId": "uuid",
          "displayName": "Diego Nunes",
          "similarity": 0.61
        },
        {
          "userId": "uuid",
          "displayName": "Bruno Melo",
          "similarity": 0.40
        }
      ],
      "explanation": "Usuários similares: Diego, Bruno também têm este ativo."
    }
  ]
}
```

`explanation` é string determinística gerada no Go (sem LLM). Campo preparado para override por job LLM no futuro.

---

## Similarity

### `GET /v1/users/{id}/similarity`

Ranking de todos os outros usuários por Jaccard.

| Query | Tipo | Default |
|-------|------|---------|
| `k` | int | todos |
| `minSimilarity` | float | 0 |

```json
{
  "userId": "uuid",
  "neighbors": [
    {
      "userId": "uuid",
      "displayName": "Elena Castro",
      "profile": "conservador",
      "similarity": 0.67,
      "sharedHoldings": ["TESOURO", "CDB"]
    }
  ]
}
```

---

## Graph (visualização)

### `GET /v1/graph`

Payload para o canvas do Next.js.

| Query | Tipo | Descrição |
|-------|------|-----------|
| `selectedUserId` | uuid | Destaca vizinhos e recs desse usuário (opcional) |
| `includeAssets` | bool | default true |
| `includeSimilarityEdges` | bool | default true |
| `similarityMin` | float | default 0 |

```json
{
  "nodes": [
    {
      "id": "uuid",
      "kind": "user",
      "label": "Ana Lima",
      "initials": "AL",
      "profile": "conservador",
      "avatarColor": "#7F77DD",
      "meta": { "holdingCount": 3 }
    },
    {
      "id": "uuid",
      "kind": "asset",
      "label": "PETR4",
      "ticker": "PETR4",
      "assetType": "acao",
      "riskLevel": "alto"
    }
  ],
  "edges": [
    { "kind": "owns", "from": "user-uuid", "to": "asset-uuid" },
    { "kind": "sim", "from": "user-uuid", "to": "user-uuid", "weight": 0.5 }
  ],
  "highlight": {
    "selectedUserId": "uuid",
    "neighborUserIds": ["uuid"],
    "recommendedAssetIds": ["uuid"],
    "ownedAssetIds": ["uuid"]
  },
  "stats": {
    "userCount": 10,
    "assetCount": 10,
    "ownershipEdgeCount": 34,
    "similarityEdgeCount": 28
  }
}
```

Layout (`x`, `y`) **não** vem do backend — o frontend posiciona (círculo, force-directed, etc.).

---

## Internal / dev

### `POST /v1/internal/seed-demo`

Requer header `X-Internal-Token: {INTERNAL_JOB_TOKEN}`.

Idempotente: apaga e recria seed do protótipo HTML.

```json
{
  "usersCreated": 10,
  "assetsCreated": 10,
  "holdingsCreated": 34
}
```

### `POST /v1/internal/ping-job` (fase S3)

Enfileira `job.ping` no Redis. Resposta `202` + `jobId`.

---

## Auth (fase S10)

### `POST /v1/auth/register`

```json
{ "email": "ana@example.com", "password": "...", "displayName": "Ana Lima", "profile": "conservador" }
```

### `POST /v1/auth/login`

```json
{ "email": "ana@example.com", "password": "..." }
```

Resposta:

```json
{ "accessToken": "jwt...", "expiresIn": 86400 }
```

Rotas mutáveis passam a exigir `Authorization: Bearer <token>` quando auth estiver ativo.

---

## Jobs assíncronos (fase W)

### `POST /v1/users/{id}/recommendations/{ticker}/explain`

Enfileira narrativa LLM. `202` + `jobId`.

### `GET /v1/explanation-jobs/{jobId}`

```json
{
  "id": "uuid",
  "status": "completed",
  "result": {
    "narrative": "O IVVB11 é um ETF que replica o S&P 500..."
  }
}
```

### `POST /v1/assets/{ticker}/ingest`

Enfileira scrape de página RI. `202` + `jobId`.

### `GET /v1/ingestion-jobs/{jobId}`

Status e preview do conteúdo extraído.
