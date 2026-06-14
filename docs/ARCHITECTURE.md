# Arquitetura do backend — Invest Graph

Documento vivo: define **o quê**, **onde** e **porquê** do backend de recomendação de investimentos por **collaborative filtering em grafos**.

O protótipo HTML (`collab_filtering_grafos.html`) já prova o algoritmo (Jaccard, k-NN, grafo bipartido). Este backend materializa os mesmos conceitos com API REST, Postgres e a mesma arquitetura em camadas usada em `lingo/backend`.

O plano de entrega faseada está em [PHASES.md](./PHASES.md).

Planejamento de extensões e material acadêmico: [planning-roadmap.md](./planning-roadmap.md).

---

## 1. Objetivos

| Objetivo | Implicação |
|----------|------------|
| **Demo acadêmica sólida** | API Go síncrona; algoritmo determinístico e auditável; dados seed do protótipo. |
| **Explicabilidade nativa** | Recomendações trazem `whyUsers` e scores Jaccard — sem caixa-preta de ML. |
| **Extensível** | Worker Python opcional para ingestão de páginas RI e narrativa LLM (fases futuras). |
| **Alinhamento com Lingo** | Mesmo layout de pastas, camadas handler→service→repository, migrações SQL, compose. |

---

## 2. Visão geral dos runtimes

```
┌─────────────────────────────────────────────────────────────────┐
│  Next.js (frontend)                                             │
│  - Grafo interativo, painéis de usuários e recomendações        │
└────────────────────────────┬────────────────────────────────────┘
                             │ REST /v1
┌────────────────────────────▼────────────────────────────────────┐
│  API Go (server/) — Fase 1–2                                    │
│  - CRUD users, assets, holdings                                 │
│  - GET graph, similarity, recommendations (Jaccard + k-NN)      │
│  - Auth JWT (opcional na demo; recomendado antes de produção)     │
└────────────────────────────┬────────────────────────────────────┘
                             │
         ┌───────────────────┼───────────────────┐
         ▼                   ▼                   ▼
   PostgreSQL            Redis (fila)      (futuro) Worker Python
   fonte de verdade       jobs assíncronos   ingestão RI + LLM explain
```

| Camada | Runtime | Papel |
|--------|---------|--------|
| **API HTTP** | **Go** (`server/`) | REST `/v1`, auth, CRUD, **motor de recomendação síncrono**, enqueue de jobs pesados. |
| **Consumidor de fila** | **Python** (`worker/`) — *fase W* | Scraping de páginas "para investidores", enriquecimento de metadados, explicação LLM. |
| **Agendamento** | **Python** (`scheduler/`) — *fase A* | Rebuild periódico de cache de similaridade; re-ingestão de ativos. |
| **Contratos** | `docs/contracts/` | JSON de mensagens Redis (`schema_version`, `type`, `payload`). |

**Decisão importante:** o algoritmo central (Jaccard + k-NN) **fica no Go** na Fase 1. Com dezenas ou centenas de usuários, o cálculo é instantâneo. O worker só entra quando há trabalho I/O-bound (scraping, LLM).

---

## 3. Domínio de negócio

### 3.1 Grafo bipartido

Dois tipos de nó, uma relação de posse:

```
Usuário ──possui──► Ativo
```

Tabelas: `users`, `assets`, `holdings` (aresta usuário→ativo).

### 3.2 Grafo de similaridade (derivado)

Aresta entre dois usuários com peso = **Jaccard** entre conjuntos de holdings:

```
Jaccard(A, B) = |holdings_A ∩ holdings_B| / |holdings_A ∪ holdings_B|
```

Não precisa ser persistido no MVP; pode ser cacheado em `user_similarity_cache` quando escalar.

### 3.3 Algoritmo de recomendação

Portado do protótipo (`getRecommendations`):

1. Dado usuário-alvo `U`
2. Para cada outro usuário `V`: calcular Jaccard(U, V)
3. Selecionar top-`k` vizinhos (k-NN)
4. Para cada ativo `A` dos vizinhos que `U` não possui: `score(A) += sim(U, vizinho)`
5. Ordenar por score decrescente; retornar top-N
6. Cada item inclui `whyUsers` (vizinhos que possuem o ativo)

Parâmetros de query: `?k=4&limit=5` (defaults do protótipo).

### 3.4 Perfis de investidor

Rótulo descritivo (`conservador`, `moderado`, `arrojado`) — **não entra no score**. Serve para UI e clusters futuros (Louvain). O algoritmo usa apenas a estrutura da carteira.

---

## 4. Layout de pastas (`backend/`)

```text
backend/
  .env.example
  docker-compose.yml
  docker-compose.dev.yml
  migrations/
  docs/
    ARCHITECTURE.md          ← este ficheiro
    PHASES.md
    API.md                   ← contrato HTTP resumido
    SERVER_LAYERS_AND_ERRORS.md
    adr/
    contracts/               ← mensagens Redis (fases W/A)
  server/                    # Go HTTP API
    go.mod
    cmd/server/main.go
    cmd/migrate/main.go
    Dockerfile
    internal/
      httpserver/            # handlers por recurso
      user/repository|service/
      asset/repository|service/
      holding/repository|service/
      graph/service/         # montagem de nós/arestas para o canvas
      recommendation/service/  # Jaccard, k-NN, scoring
      similarity/service/    # opcional: cache + rebuild
      models/
      apperrors/
      middleware/
      platform/postgres/
      platform/redis/
      migrate/
      queue/                 # enqueue (fase S3+)
      auth/
      openapi/openapi.yaml
  worker/                    # Python — fase W (opcional no MVP)
  scheduler/                 # Python — fase A (opcional no MVP)
  tests/e2e/
```

### 4.1 Domínios Go

| Domínio | Repository | Service | Responsabilidade |
|---------|------------|---------|------------------|
| `user` | sim | sim | CRUD, perfil, listagem |
| `asset` | sim | sim | CRUD de ativos (ticker, tipo, risco, yield) |
| `holding` | sim | sim | Posse usuário↔ativo; substitui lista inteira ou add/remove |
| `graph` | — | sim | Agrega users+assets+holdings+sim edges para visualização |
| `recommendation` | — | sim | Jaccard, k-NN, scoring, `whyUsers` |
| `similarity` | opcional | sim | Cache materializado; rebuild batch |
| `assetdocument` | fase W | fase W | Textos RI scrapeados |
| `explanationjob` | fase W | fase W | Jobs LLM para narrar recomendação |

`graph` e `recommendation` são **serviços puros** (sem tabela própria) — leem `holding` + `user` + `asset`.

---

## 5. Modelo de dados (Postgres)

### 5.1 Tabelas principais

```sql
users
  id              UUID PK
  display_name    TEXT NOT NULL
  profile         TEXT NOT NULL  -- conservador | moderado | arrojado
  initials        TEXT
  avatar_color    TEXT           -- hex, ex. #7F77DD
  created_at      TIMESTAMPTZ
  updated_at      TIMESTAMPTZ

assets
  id              UUID PK
  ticker          TEXT UNIQUE NOT NULL   -- PETR4, TESOURO
  name            TEXT NOT NULL
  asset_type      TEXT NOT NULL          -- acao | fii | renda_fixa | etf
  sector          TEXT
  risk_level      TEXT                   -- baixo | médio | alto
  yield_label     TEXT                   -- "12%", "var", "—"
  created_at      TIMESTAMPTZ
  updated_at      TIMESTAMPTZ

holdings
  user_id         UUID FK → users
  asset_id        UUID FK → assets
  created_at      TIMESTAMPTZ
  PRIMARY KEY (user_id, asset_id)
```

### 5.2 Tabelas auxiliares (fases posteriores)

```sql
user_similarity_cache     -- par ordenado (user_a < user_b), jaccard, computed_at
asset_documents           -- asset_id, source, url, content, fetched_at
ingestion_jobs            -- status de scrape RI
explanation_jobs          -- status de narrativa LLM
```

### 5.3 Índices

- `holdings(user_id)`, `holdings(asset_id)` — travessia do grafo bipartido
- `assets(ticker)` — lookup por ticker na API pública
- `users(profile)` — filtros na listagem (opcional)

---

## 6. API HTTP (`/v1`)

Detalhe completo em [API.md](./API.md). Resumo:

| Método | Rota | Descrição |
|--------|------|-----------|
| GET | `/health` | Liveness |
| GET | `/ready` | Postgres (+ Redis quando existir) |
| GET | `/v1/users` | Lista usuários (`?profile=`, `?limit=`, `?offset=`) |
| GET | `/v1/users/{id}` | Detalhe + holdings embutidos |
| POST | `/v1/users` | Criar usuário |
| PATCH | `/v1/users/{id}` | Atualizar nome/perfil |
| GET | `/v1/users/{id}/holdings` | Lista de tickers/ativos |
| PUT | `/v1/users/{id}/holdings` | Substitui carteira inteira |
| GET | `/v1/assets` | Lista ativos |
| GET | `/v1/assets/{ticker}` | Detalhe por ticker |
| POST | `/v1/assets` | Criar ativo |
| **GET** | **`/v1/users/{id}/recommendations`** | **Core: top-N com score e whyUsers** |
| GET | `/v1/users/{id}/similarity` | Ranking Jaccard vs outros usuários |
| GET | `/v1/graph` | Payload para o canvas (nodes + edges) |
| POST | `/v1/internal/seed-demo` | Carrega dados do protótipo HTML (dev) |

Query params de recomendação: `k` (vizinhos, default 4), `limit` (top ativos, default 5).

### 6.1 Formato de resposta — recomendação

```json
{
  "userId": "uuid",
  "params": { "k": 4, "limit": 5 },
  "recommendations": [
    {
      "asset": {
        "ticker": "IVVB11",
        "name": "IVVB11 S&P500",
        "assetType": "etf",
        "riskLevel": "médio",
        "yieldLabel": "var"
      },
      "score": 0.73,
      "whyUsers": [
        { "userId": "uuid", "displayName": "Diego", "similarity": 0.61 }
      ]
    }
  ]
}
```

### 6.2 Formato de resposta — grafo

```json
{
  "nodes": [
    { "id": "uuid", "kind": "user", "label": "Ana Lima", "initials": "AL", "profile": "conservador", "x": null, "y": null },
    { "id": "uuid", "kind": "asset", "label": "PETR4", "assetType": "acao" }
  ],
  "edges": [
    { "kind": "owns", "from": "user-uuid", "to": "asset-uuid" },
    { "kind": "sim", "from": "user-uuid", "to": "user-uuid", "weight": 0.5 }
  ],
  "stats": { "userCount": 10, "assetCount": 10, "similarityEdgeCount": 28 }
}
```

Posições `x/y` são responsabilidade do frontend (layout no canvas). O backend envia topologia; o Next posiciona.

---

## 7. Camadas e erros

Igual ao Lingo — ver [SERVER_LAYERS_AND_ERRORS.md](./SERVER_LAYERS_AND_ERRORS.md).

```
Handler → Service → Repository
```

- **Repository:** só GORM/Postgres; retorna `gorm.ErrRecordNotFound` cru
- **Service:** Jaccard, k-NN, validação, mapeia erros → `apperrors`
- **Handler:** parse HTTP, JSON, `apperrors.WriteError`

Códigos de erro: `{DOMAIN}_{VERB}_V1_{LAYER}_{REASON}` (ex. `USER_GET_V1_SERVICE_USER_NOT_FOUND`).

---

## 8. Configuração

Variáveis de ambiente (`.env.example` na raiz do `backend/`):

| Variável | Uso |
|----------|-----|
| `HTTP_ADDR` | `:8080` |
| `DATABASE_URL` | Postgres DSN |
| `REDIS_URL` | Fila (fase S3+) |
| `REDIS_QUEUE_KEY` | `investgraph:jobs` |
| `AUTH_JWT_SECRET` | JWT HS256 |
| `MIGRATIONS_DIR` | `/migrations` no Docker |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000` |
| `RECOMMENDATION_DEFAULT_K` | `4` |
| `RECOMMENDATION_DEFAULT_LIMIT` | `5` |
| `SIMILARITY_MIN_THRESHOLD` | `0` (arestas com Jaccard > 0) |

---

## 9. Docker Compose

Serviços na Fase 1:

```text
postgres  → healthcheck
redis     → healthcheck (mesmo que fila vazia no MVP)
api       → build server/Dockerfile, porta 127.0.0.1:8080
```

`worker` e `scheduler` entram no compose na Fase G2/W/A, com `profiles: ["full"]` ou compose overlay separado para não complicar a demo.

---

## 10. O que fica de fora do MVP

| Item | Motivo | Fase |
|------|--------|------|
| Elasticsearch | Sem volume de texto ainda | W+ |
| Neo4j | Postgres + algoritmo em Go basta academicamente | — |
| LLM no path crítico | Explicabilidade vem do grafo; LLM é cosmético | W |
| Scraping em tempo real | Frágil na demo; seed estático primeiro | W |
| Auth obrigatório | Demo pode rodar aberta; auth antes de deploy público | S6 |

---

## 11. Seed de demonstração

`POST /v1/internal/seed-demo` (protegido por `INTERNAL_JOB_TOKEN`) recria os 10 usuários e 10 ativos do `collab_filtering_grafos.html`:

- Usuários U01–U10 com perfis e holdings idênticos ao protótipo
- Ativos PETR4, VALE3, ITUB4, XPML11, KNRI11, TESOURO, CDB, BOVA11, IVVB11, BTLG11

Isso garante que a API reproduz exatamente o comportamento do HTML na apresentação.

---

## 12. Decisões registadas (ADRs)

| ADR | Decisão |
|-----|---------|
| 0001 | GORM + Postgres + handler/service/repository (espelho Lingo) |
| 0002 | Algoritmo de recomendação síncrono no Go, não no worker |
| 0003 | Grafo de visualização: backend envia topologia; frontend faz layout |
| 0004 | Ticker como identificador público de ativo (`/v1/assets/{ticker}`) |

ADRs completos em `docs/adr/` conforme forem formalizados.
