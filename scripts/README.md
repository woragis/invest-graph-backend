# Scripts de teste

## Testes existentes

| Tipo | Onde | Comando |
|------|------|---------|
| **Unit Go** | `server/internal/path/*_test.go` | BFS, DFS, Dijkstra, A* (caminho explicativo) |
| **Unit Go** | `server/internal/recommendation/service/*_test.go` | Jaccard + recomendações Ana |
| **Unit Go** | `server/internal/cluster/service/louvain_test.go` | Louvain / modularity |
| **Unit Python** | `worker/tests/test_mock_llm.py` | Mock LLM narrative |
| **E2E HTTP** | `server/e2e/smoke_test.go` | Fluxo demo completo via API |
| **Frontend** | — | sem testes automatizados ainda |

Não há Playwright/Cypress — o e2e cobre backend + worker via HTTP.

## Rodar tudo (unit + docker + e2e)

```bash
cd backend
bash scripts/run-all-tests.sh
```

## Só e2e (stack já no ar)

```bash
cd backend/server
API_BASE=http://127.0.0.1:8080 go test -tags=e2e ./e2e/... -v
```

## Só unit

```bash
cd backend/server && go test ./...
cd backend/worker && PYTHONPATH=. pytest tests/ -q
```
