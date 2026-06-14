# RI Scraper — API HTTP e contrato de fila

Convenção global de mensagens: `docs/contracts/CONVENTION.md` (criar junto com fase W1).

---

## HTTP — ingestão

### `POST /v1/assets/{ticker}/ingest`

Enfileira scrape RI para o ativo.

**Resposta:** `202 Accepted`

```json
{
  "jobId": "uuid",
  "ticker": "PETR4",
  "status": "pending"
}
```

**Erros:**

| Status | Quando |
|--------|--------|
| 404 | Ticker não existe |
| 409 | Job pendente/running para mesmo ticker (opcional) |
| 503 | Redis indisponível |

---

### `GET /v1/ingestion-jobs/{jobId}`

```json
{
  "id": "uuid",
  "assetId": "uuid",
  "ticker": "PETR4",
  "status": "completed",
  "documentsFound": 5,
  "documentsSaved": 4,
  "errorCode": null,
  "errorMessage": null,
  "startedAt": "2026-06-06T14:00:00Z",
  "finishedAt": "2026-06-06T14:00:12Z",
  "createdAt": "2026-06-06T14:00:00Z"
}
```

---

### `GET /v1/assets/{ticker}/documents`

Lista documentos RI já ingeridos (leitura síncrona).

```json
{
  "ticker": "PETR4",
  "documents": [
    {
      "id": "uuid",
      "source": "ri_site",
      "title": "Petrobras — Relações com Investidores",
      "canonicalUrl": "https://...",
      "snippet": "Primeiros 300 caracteres do content...",
      "fetchedAt": "2026-06-06T14:00:12Z"
    }
  ]
}
```

`snippet` gerado no handler; `content` completo só em `GET .../documents/{id}` se necessário.

---

## Mensagem Redis — `asset.ingest`

Envelope (alinhado Lingo):

```json
{
  "schema_version": 1,
  "type": "asset.ingest",
  "payload": {
    "job_id": "uuid",
    "asset_id": "uuid",
    "ticker": "PETR4",
    "requested_at": "2026-06-06T14:00:00Z"
  }
}
```

### Handler worker (Python)

```
worker/investgraph_worker/handlers/asset_ingest.py
```

Pseudo-fluxo:

```python
async def handle_asset_ingest(payload: dict) -> None:
    ticker = payload["ticker"]
    urls = REGISTRY.get_urls(ticker)
    for url in urls:
        html_or_pdf = await fetch(url)
        text = extract(ticker, url, html_or_pdf)
        save_document(asset_id, canonical_url(url), text)
    mark_job_completed(payload["job_id"])
```

---

## Códigos de erro do worker (persistidos em `ingestion_jobs`)

| error_code | Significado |
|------------|-------------|
| `INGEST_FETCH_FAILED` | Falha HTTP em todas as URLs |
| `INGEST_EXTRACT_EMPTY` | HTML obtido mas extractor vazio |
| `INGEST_PDF_UNSUPPORTED` | PDF sem texto extraível |
| `INGEST_DB_ERROR` | Falha ao gravar Postgres |

---

## Variáveis de ambiente (worker)

| Variável | Default |
|----------|---------|
| `WORKER_BRPOP_TIMEOUT_S` | 5 |
| `WORKER_HANDLER_TIMEOUT_S` | 120 |
| `INGEST_HTTP_TIMEOUT_S` | 20 |
| `INGEST_USER_AGENT` | `InvestGraph-RI-Bot/1.0 (+academic)` |
| `INGEST_RATE_LIMIT_MS` | 1000 entre requests |
