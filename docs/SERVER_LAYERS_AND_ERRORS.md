# Camadas do servidor e erros — Invest Graph

Espelha o padrão de `lingo/backend/docs/SERVER_LAYERS_AND_ERRORS.md`.

---

## Fluxo de uma request

```
HTTP Request
    → middleware (CORS, request_id, rate limit)
    → Handler (httpserver/)
        parse path/query/body
        auth (JWT) se rota protegida
    → Service ({domain}/service/)
        regras de negócio
        Jaccard, k-NN (recommendation)
        validação
    → Repository ({domain}/repository/)
        GORM / Postgres
    ← erro ou DTO
    → Handler serializa JSON ou apperrors.WriteError
```

---

## Responsabilidades por camada

### Handler (`internal/httpserver/`)

- Um ficheiro por recurso: `users.go`, `assets.go`, `holdings.go`, `recommendations.go`, `graph.go`
- `json.Decoder` com `DisallowUnknownFields()` em POST/PATCH/PUT
- Não contém Jaccard nem SQL
- Chama `SubjectFromBearer` em rotas autenticadas

### Service (`internal/{domain}/service/`)

- Único lugar para Jaccard, k-NN, scoring, montagem do grafo
- Mapeia `gorm.ErrRecordNotFound` → `apperrors.NotFound`
- Valida invariantes (ex.: ticker existe antes de adicionar holding)
- Pode chamar múltiplos repositories (recommendation usa user + holding + asset)

### Repository (`internal/{domain}/repository/`)

- Apenas GORM
- Sem `apperrors`
- Transações para operações multi-tabela (ex.: `ReplaceHoldings`)

### Serviços sem repository

`graph/service` e `recommendation/service` são **orquestradores** — injetam repos de user, asset, holding.

---

## Pacote `apperrors`

```
internal/apperrors/
  errors.go    # type Error, Kind, constructors
  codes.go     # Code*, Msg* — um código por branch
  http.go      # WriteError, Kind → status
```

### Kind → HTTP

| Kind | Status |
|------|--------|
| Invalid | 400 |
| Unauthorized | 401 |
| Forbidden | 403 |
| NotFound | 404 |
| Conflict | 409 |
| Internal | 500 |
| Unavailable | 503 |

### Convenção de códigos

`{RESOURCE}_{VERB}_V1_{LAYER}_{REASON}`

Exemplos:

- `USER_GET_V1_SERVICE_USER_NOT_FOUND`
- `HOLDING_PUT_V1_SERVICE_ASSET_NOT_FOUND`
- `RECOMMENDATION_GET_V1_SERVICE_USER_NOT_FOUND`
- `ASSET_POST_V1_SERVICE_TICKER_CONFLICT`

---

## Domínios e dependências (DI em `main.go`)

```go
// repositories
userRepo := userrepo.New(db)
assetRepo := assetrepo.New(db)
holdingRepo := holdingrepo.New(db)

// services
userSvc := usersvc.New(userRepo)
assetSvc := assetsvc.New(assetRepo)
holdingSvc := holdingsvc.New(holdingRepo, assetRepo)
recSvc := recommendationsvc.New(userRepo, holdingRepo, assetRepo)
graphSvc := graphsvc.New(userRepo, holdingRepo, assetRepo, recSvc)

// httpserver.App
app := &httpserver.App{
    Users: userSvc,
    Assets: assetSvc,
    Holdings: holdingSvc,
    Recommendations: recSvc,
    Graph: graphSvc,
    ...
}
```

---

## Testes por camada

| Camada | O quê testar |
|--------|--------------|
| `recommendation/service` | Jaccard, k-NN, scores — **testes unitários com dados do protótipo** |
| `graph/service` | Contagem de arestas, filtros de highlight |
| `repository` | Integração com Postgres (testcontainers ou DB de teste) |
| `httpserver` | `httptest` — status codes, shape JSON |

O teste de ouro para S7:

```
Ana (TESOURO, CDB, KNRI11) → recomenda ativos dos vizinhos conservadores/moderados
Carla (PETR4, VALE3, BOVA11) → recomenda ativos dos vizinhos arrojados
Scores batem com o HTML para os mesmos inputs
```
