# Plano de entrega em fases — backend Invest Graph

Complementa [ARCHITECTURE.md](./ARCHITECTURE.md). Prefixos: **G** (geral), **S** (server Go), **A** (scheduler), **W** (worker).

Critério de fase fechada: compose sobe, health/readiness verdes, critério de aceitação satisfeito.

---

## Mapa de fases

| Bloco | Prefixo | Conteúdo |
|-------|---------|----------|
| Geral | **G** | Compose, migrações, contratos, CI |
| Servidor HTTP (Go) | **S** | API, Postgres, motor de recomendação |
| Agendador (Python) | **A** | Rebuild de cache, re-ingestão |
| Worker (Python) | **W** | Scraping RI, explicação LLM |

**MVP acadêmico = G0–G6 + S1–S9.** Extensões pós-MVP: S13 (clusters), S14 (explicação LLM), W1–W3 (worker). Scheduler continua futuro.

---

## Fases gerais (G)

| Fase | Entrega | Critério de aceitação | Status |
|------|---------|------------------------|--------|
| **G0** | `.env.example` | `POSTGRES_*`, `REDIS_URL`, `HTTP_ADDR`, `AUTH_JWT_SECRET` documentados | ✅ |
| **G1** | Compose: dados | Postgres 16 + Redis 7, volumes, healthchecks | ✅ |
| **G2** | Compose: API + worker | Serviços `api` e `worker`, `depends_on` healthy | ✅ |
| **G3** | Rede dev | `docker-compose.dev.yml` expõe Postgres `15432`, Redis `16379` | ✅ |
| **G4** | Contratos de fila | `docs/contracts/CONVENTION.md` + schemas `asset.ingest`, `recommendation.explain` | parcial |
| **G5** | Migrações | `000001_init.sql` (users, assets, holdings); runner Go | ✅ |
| **G6** | CI mínimo | `go test ./...` no `server/`; validação de contratos JSON | pendente |

---

## Fases do servidor (S)

| Fase | Entrega | Critério de aceitação | Status |
|------|---------|------------------------|--------|
| **S1** | Esqueleto | `go.mod`, `cmd/server/main.go`, `GET /health` → 200 | ✅ |
| **S2** | Postgres | `GET /ready` falha sem DB; pool GORM | ✅ |
| **S3** | Redis | Cliente + ping; `queue.Client` com `LPUSH` | ✅ |
| **S4** | Migrações | SQL aplicado no bootstrap; `cmd/migrate` standalone | ✅ |
| **S5** | Domínio `asset` | CRUD `/v1/assets`, `/v1/assets/{ticker}` | ✅ |
| **S6** | Domínio `user` + `holding` | CRUD users; `PUT /v1/users/{id}/holdings` | ✅ |
| **S7** | **`recommendation`** | `GET /v1/users/{id}/recommendations` com Jaccard + k-NN idêntico ao HTML | ✅ |
| **S8** | **`similarity` + `graph`** | `GET /v1/users/{id}/similarity`; `GET /v1/graph` | ✅ |
| **S9** | Seed demo | `POST /v1/internal/seed-demo` recria dados do protótipo | ✅ |
| **S10** | Auth MVP | `POST /v1/auth/register`, `POST /v1/auth/login`, JWT Bearer | pendente |
| **S11** | Contrato HTTP | OpenAPI em `/v1/openapi.yaml`; erros `code` + `message` | parcial |
| **S12** | Endurecimento | CORS, rate limit, request_id, métricas | ✅ |
| **S13** | **Clusters Louvain** | `GET /v1/graph/clusters`; `GET /v1/users/{id}/cluster` | ✅ |
| **S14** | **Explicação LLM** | `POST .../explain`; `GET /v1/explanation-jobs/{jobId}`; fila Redis | ✅ |

### Ordem sugerida de implementação

```
S1 → S2 → S4 → S5 → S6 → S7 → S8 → S9   ← MVP demo (sem auth)
S10 → S11 → S12                          ← produção / portfolio
S3                                       ← quando worker for necessário
```

S7 é o coração do TCC — prioridade máxima após CRUD básico.

---

## Fases do worker (W)

| Fase | Entrega | Critério de aceitação | Status |
|------|---------|------------------------|--------|
| **W1** | Esqueleto Python | Consome `investgraph:jobs`, loop Redis | ✅ |
| **W2** | `asset.ingest` | Scrape página RI → grava `asset_documents` | pendente |
| **W3** | `recommendation.explain` | LLM lê snapshot → texto narrativo (mock no CI) | ✅ |
| **W4** | Testes | pytest com fixtures; sem chamada LLM real no CI | pendente |

---

## Fases do scheduler (A) — futuro

| Fase | Entrega | Critério de aceitação |
|------|---------|------------------------|
| **A1** | Esqueleto | Enfileira `similarity.rebuild` diário |
| **A2** | Re-ingestão | Re-enfileira `asset.ingest` para ativos stale |

---

## Checklist MVP (apresentação à banca)

- [x] `docker compose up` sobe API + Postgres + Redis + worker
- [x] Seed demo carrega 10 usuários e 10 ativos do protótipo
- [ ] `GET /v1/users/{ana-id}/recommendations` retorna IVVB11 para Ana (validar manualmente)
- [x] `GET /v1/graph` retorna nós e arestas `owns` + `sim`
- [ ] Trocar usuário conservador → arrojado muda recomendações (validar manualmente)
- [ ] Next.js consome API e reproduz visual do HTML (frontend com commits pendentes)

---

## Estimativa de esforço (ordem de grandeza)

| Bloco | Esforço |
|-------|---------|
| G0–G3 + S1–S4 | 1–2 dias (scaffold + infra) |
| S5–S6 (CRUD) | 1–2 dias |
| S7–S8 (algoritmo + graph) | 1–2 dias |
| S9 (seed) | meio dia |
| S10–S12 | 2–3 dias |
| W1–W3 (worker) | 1 semana+ |
