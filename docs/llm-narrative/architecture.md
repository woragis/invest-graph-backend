# LLM narrativo — arquitetura

Espelha Lingo/FakeRadar: **Go enfileira**, **Python worker** chama LLM.

---

## Diagrama

```
POST /v1/users/{id}/recommendations/{ticker}/explain
    → Go cria explanation_job (pending)
    → LPUSH recommendation.explain
    → 202 + jobId

Worker Python
    → lê recommendation já persistida OU reconstrói JSON via API interna
    → monta prompt (system + user JSON)
    → OpenAI gpt-4o-mini / Anthropic haiku
    → grava explanation_jobs.result.narrative

GET /v1/explanation-jobs/{jobId}
```

**Alternativa mais simples (sem worker):** route Go chama LLM diretamente com timeout 30s — aceitável para demo com 1 usuário; worker preferível para alinhar com Lingo.

---

## Dados no prompt (somente fatos do backend)

```json
{
  "user": {
    "displayName": "Ana Lima",
    "profile": "conservador",
    "holdings": ["TESOURO", "CDB", "KNRI11"]
  },
  "recommendation": {
    "ticker": "IVVB11",
    "name": "IVVB11 S&P500",
    "assetType": "etf",
    "riskLevel": "médio",
    "score": 0.73,
    "rank": 1
  },
  "whyUsers": [
    { "displayName": "Diego Nunes", "similarity": 0.61 },
    { "displayName": "Bruno Melo", "similarity": 0.40 }
  ],
  "deterministicExplanation": "Usuários similares: Diego, Bruno também têm este ativo."
}
```

Proibição explícita no system prompt: não inventar tickers, yields ou vizinhos fora do JSON.

---

## Tabela `explanation_jobs` (planejada)

```sql
CREATE TABLE explanation_jobs (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    asset_id UUID NOT NULL REFERENCES assets(id),
    status TEXT CHECK (status IN ('pending','running','completed','failed')),
    input_snapshot JSONB NOT NULL,
    narrative TEXT,
    model TEXT,
    tokens_used INT,
    error_message TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    finished_at TIMESTAMPTZ
);
```

`input_snapshot` = JSON acima (auditoria).

---

## Frontend

- Botão "Explicar com IA" no card top da recomendação
- Poll jobId → exibe narrative abaixo do `explanation` determinístico
- Loading skeleton; erro → fallback só texto determinístico

---

## Custo e mock

- `WORKER_LLM_ENABLED=0` → resposta mock fixa (CI e apresentação sem API key)
- Estimativa: ~500 tokens/request → centavos com gpt-4o-mini

---

## Compliance (texto fixo no prompt)

> "Você é um assistente educacional. Não dê aconselhamento financeiro personalizado. Baseie-se apenas no JSON. Inclua que isto não é recomendação de investimento."
