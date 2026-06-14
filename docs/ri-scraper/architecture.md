# RI Scraper — Arquitetura

Alinhado ao layout `lingo/backend`: **Go enfileira**, **Python consome**, **Postgres persiste**.

---

## Diagrama

```
┌──────────────┐
│  Next.js     │  (opcional) botão "Atualizar RI"
└──────┬───────┘
       │ POST /v1/assets/{ticker}/ingest
┌──────▼───────────────────────────────────────┐
│  API Go (server/)                               │
│  - valida ticker                                │
│  - cria ingestion_job (status: pending)         │
│  - LPUSH Redis: { type: "asset.ingest", ... }   │
│  - responde 202 + jobId                         │
└──────┬─────────────────────────────────────────┘
       │
┌──────▼───────┐     BRPOP      ┌─────────────────────────┐
│  Redis       │ ─────────────► │  worker/ (Python)        │
│  investgraph │                │  - handler asset.ingest  │
│  :jobs       │                │  - httpx + BeautifulSoup │
└──────────────┘                │  - PDF extract           │
                                │  - grava asset_documents │
                                └───────────┬───────────────┘
                                            │
                                ┌───────────▼───────────────┐
                                │  PostgreSQL               │
                                │  ingestion_jobs             │
                                │  asset_documents            │
                                └───────────────────────────┘
```

---

## Runtimes

| Componente | Runtime | Responsabilidade |
|------------|---------|------------------|
| Enqueue + status API | Go | Transacional, idempotência de job, auth futura |
| Scrape + parse | Python | I/O de rede, HTML/PDF, libs de parsing |
| Scheduler (opcional) | Python | Re-ingestão periódica (fase A) |

**Por que Python no worker:** mesmo racional do Lingo e do FakeRadar (`ai/app/services/scraper.py`) — `httpx`, BeautifulSoup, PDF libs já são ecossistema Python.

**Por que não scrape no Go:** possível, mas duplica o padrão FakeRadar sem ganho no MVP.

---

## Fluxo de um job `asset.ingest`

1. Cliente chama `POST /v1/assets/PETR4/ingest`
2. Go verifica que o ativo existe em `assets`
3. Go insere `ingestion_jobs` com `status = pending`
4. Go publica mensagem Redis (ver [api-and-queue-contract.md](./api-and-queue-contract.md))
5. Worker recebe mensagem, marca job `running`
6. Worker resolve URLs do registry (`extractor-registry.md`) para o ticker
7. Para cada URL: fetch → extract → dedupe por URL canônica
8. Worker grava linhas em `asset_documents`, atualiza job `completed` ou `failed`
9. Cliente poll `GET /v1/ingestion-jobs/{jobId}`

---

## Dedupe e idempotência

Inspirado em `projeto/backend/src/lib/canonical.ts` (FakeRadar):

- Normalizar URL: lowercase host, strip UTM, trim trailing slash
- Unique constraint: `(asset_id, canonical_url)`
- Re-ingestão: upsert `content`, atualizar `fetched_at`

Jobs duplicados para o mesmo ticker em curto intervalo: opcional lock Redis `ingest:lock:{ticker}` TTL 5 min.

---

## Falhas e resiliência

| Cenário | Comportamento |
|---------|---------------|
| HTTP 403/timeout | Job `failed` com `error_code`; documentos parciais preservados |
| PDF corrompido | Log + skip arquivo; não falha job inteiro se ≥1 doc OK |
| Layout RI mudou | Extractor retorna vazio; alerta em log; fallback link-only |
| Demo ao vivo | **Não** depender de scrape; usar seed prévio em `asset_documents` |

---

## Integração com o frontend

MVP UI (futuro):

- No card de recomendação: link "Ver página RI" + snippet (primeiros 300 chars)
- Badge "documentos: N" no detalhe do ativo
- Status do job: spinner durante ingest

O grafo e o score **não mudam** após ingest.

---

## Docker Compose (quando ativar)

Adicionar ao `docker-compose.yml` existente:

```yaml
worker:
  build: ./worker
  environment:
    DATABASE_URL: ...
    REDIS_URL: ...
    REDIS_QUEUE_KEY: investgraph:jobs
  depends_on:
    postgres: { condition: service_healthy }
    redis: { condition: service_healthy }
```

Perfil opcional `compose --profile full` para não obrigar worker na demo mínima.
