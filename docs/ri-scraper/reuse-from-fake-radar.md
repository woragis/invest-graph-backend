# RI Scraper — Reuso do projeto FakeRadar

Referência: `5-topicos-avancados-em-computacao/projeto` (FakeRadar).

---

## O que reutilizar

| FakeRadar | Caminho | Uso no RI scraper |
|-----------|---------|-------------------|
| Async HTTP fetch | `ai/app/services/scraper.py` | `ri/base.py` → `fetch_url()` |
| User-Agent + headers | `scraper.py` `DEFAULT_HEADERS` | Identificar bot acadêmico |
| BeautifulSoup cleanup | `scraper.py` tag decompose | Igual antes do extractor |
| Seletores em cascata | G1: `article` → `.mc-article-body` → `main` → `p` | Por domínio em `extractor-registry.md` |
| Corte de ruído lateral | Marcadores `"Agora no g1"`, etc. | Marcadores RI: cookies, menu, footer |
| URL canonical | `backend/src/lib/canonical.ts` | Port para Python ou reimplementar em Go ao salvar |
| Serviço separado | `ai/` chamado por `backend` | `worker/` chamado por enqueue Go |
| Docker multi-service | `docker-compose.yml` | Adicionar `worker` ao compose existente |

---

## O que não reutilizar

| FakeRadar | Motivo |
|-----------|--------|
| `claim_extractor.py` | NLP de claims — irrelevante para RI |
| `fact_checker.py` / Serper | Verificação de notícias |
| `credibility_scorer.py` | Score de fake news |
| RabbitMQ logging | Opcional; Invest Graph usa Redis para jobs |
| Pipeline inline no request | RI deve ser async (jobs) |

---

## Snippet de referência (fetch)

Origem: `projeto/ai/app/services/scraper.py` (conceito)

```python
DEFAULT_HEADERS = {
    "User-Agent": "InvestGraph-RI-Bot/1.0 (academic; +https://github.com/...)",
    "Accept-Language": "pt-BR,pt;q=0.9,en;q=0.8",
}

async def fetch_url(url: str) -> tuple[bytes, str]:
    async with httpx.AsyncClient(
        timeout=20, follow_redirects=True, headers=DEFAULT_HEADERS
    ) as client:
        response = await client.get(url)
        response.raise_for_status()
        content_type = response.headers.get("content-type", "text/html")
        return response.content, content_type
```

---

## Snippet de referência (canonical URL)

Origem: `projeto/backend/src/lib/canonical.ts` (lógica)

1. Parse URL
2. Remover query params: `utm_*`, `fbclid`, etc.
3. Lowercase hostname
4. Remover trailing slash do path (exceto root)

Implementar em `worker/investgraph_worker/ri/canonical.py` com testes unitários.

---

## Dependências Python sugeridas

```
httpx>=0.27
beautifulsoup4>=4.12
pymupdf>=1.24          # ou pdfplumber
psycopg[binary]>=3.1
redis>=5.0
```

Alinhar versões com `projeto/ai/requirements.txt` onde fizer sentido.

---

## Lição aprendida do FakeRadar

Scraping **inline** no request funcionou para análise pontual de URL, mas RI precisa de:

- múltiplas páginas por ativo
- timeouts maiores (PDF)
- retry e persistência parcial

Por isso o Invest Graph adota **fila + worker** desde o desenho, embora o código de fetch/extract seja o mesmo estilo.
