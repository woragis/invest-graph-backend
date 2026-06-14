# RI Scraper — Modelo de dados

Migração prevista: `migrations/000002_ri_documents.sql` (ainda não aplicada).

---

## Tabela `asset_documents`

Texto extraído de páginas RI ou PDFs, ligado ao ativo.

```sql
CREATE TABLE asset_documents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    asset_id        UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    source          TEXT NOT NULL,          -- ri_site | cvm | pdf | manual
    canonical_url   TEXT NOT NULL,
    title           TEXT NOT NULL DEFAULT '',
    content         TEXT NOT NULL DEFAULT '',  -- texto plano extraído
    content_type    TEXT NOT NULL DEFAULT 'text/html',  -- text/html | application/pdf
    language        TEXT NOT NULL DEFAULT 'pt-BR',
    fetched_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (asset_id, canonical_url)
);

CREATE INDEX idx_asset_documents_asset_id ON asset_documents(asset_id);
CREATE INDEX idx_asset_documents_fetched_at ON asset_documents(fetched_at DESC);
```

### Campos

| Campo | Uso |
|-------|-----|
| `source` | Proveniência para auditoria (`ri_site`, `cvm`, `pdf`) |
| `canonical_url` | Dedupe; mesma lógica do FakeRadar |
| `content` | Texto para UI snippet ou LLM futuro; **não** HTML cru |
| `fetched_at` | Staleness; scheduler re-enfileira se > 30 dias |

---

## Tabela `ingestion_jobs`

Estado de jobs assíncronos (padrão Lingo `generation_jobs`).

```sql
CREATE TABLE ingestion_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    asset_id        UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    documents_found INT NOT NULL DEFAULT 0,
    documents_saved INT NOT NULL DEFAULT 0,
    error_code      TEXT,
    error_message   TEXT,
    started_at      TIMESTAMPTZ,
    finished_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ingestion_jobs_asset_id ON ingestion_jobs(asset_id);
CREATE INDEX idx_ingestion_jobs_status ON ingestion_jobs(status);
```

---

## Extensão opcional em `assets`

Sem obrigatoriedade no MVP; URLs base podem viver só no registry Python.

```sql
-- futuro
ALTER TABLE assets ADD COLUMN ri_base_url TEXT;
ALTER TABLE assets ADD COLUMN cvm_cnpj TEXT;
```

---

## Modelos GORM (quando implementar)

```
internal/models/asset_document.go
internal/models/ingestion_job.go
internal/ingestionjob/repository|service/
```

Go **não** faz scrape; apenas CRUD de jobs e leitura de `asset_documents` para API pública.

---

## Seed para demo

Script ou endpoint interno `POST /v1/internal/seed-ri-snippets` (opcional):

- Insere 1–2 `asset_documents` por ticker do protótipo com texto estático
- Permite apresentação sem worker rodando

Separado de `seed-demo` (usuários/holdings) para não misturar responsabilidades.
