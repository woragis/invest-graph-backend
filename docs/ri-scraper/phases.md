# RI Scraper — Plano de fases (W)

Complementa [../PHASES.md](../PHASES.md). Implementação **adiada** até fechamento da demo principal (grafo + recomendações).

---

## Mapa

| Fase | Entrega | Critério de aceitação |
|------|---------|------------------------|
| **W0** | Documentação | Esta pasta `docs/ri-scraper/` ✓ |
| **W1** | Worker esqueleto | Consome `job.ping`; compose profile `full` |
| **W2** | Schema + API enqueue | `000002_ri_documents.sql`; POST ingest → 202 |
| **W3** | Extractor PETR4 | ≥1 documento em `asset_documents` via job real |
| **W4** | VALE3 + ITUB4 | 3 tickers no registry |
| **W5** | API leitura + UI snippet | GET documents; card no Next.js |
| **W6** | PDF + seed RI | PDF de release; `seed-ri-snippets` para demo offline |
| **W7** | CVM (opcional) | 1 fato relevante por ticker |

---

## W1 — Worker esqueleto

```
worker/
  Dockerfile
  requirements.txt      # httpx, beautifulsoup4, psycopg, redis
  investgraph_worker/
    app.py                # BRPOP loop
    settings.py
    handlers/ping.py
```

Critério: `docker compose --profile full up` sobe worker; ping job processado.

---

## W2 — Schema + enqueue Go

- Migração `asset_documents`, `ingestion_jobs`
- `internal/ingestionjob/repository|service/`
- `POST /v1/assets/{ticker}/ingest`
- `GET /v1/ingestion-jobs/{id}`
- `docs/contracts/asset.ingest.json`

---

## W3 — Primeiro extractor

- Portar padrão `scraper.py` do FakeRadar para `ri/base.py`
- `petr4.py` com fixture de teste
- Job end-to-end: POST ingest PETR4 → poll → `completed`

---

## W5 — Frontend

- `fetchAssetDocuments(ticker)` em `frontend/src/lib/api.ts`
- Seção "Fontes RI" no `RecommendationsPanel` ou modal do ativo

---

## Estimativa

| Bloco | Esforço |
|-------|---------|
| W1–W2 | 2–3 dias |
| W3–W4 | 3–5 dias |
| W5–W6 | 2–3 dias |
| W7 CVM | 1 semana+ |

---

## O que não fazer na primeira iteracao

- Crawler genérico por sitemap
- Elasticsearch
- LLM no pipeline de ingest
- Scrape síncrono no handler Go
