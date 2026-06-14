# RI Scraper — Registry de extractors

Um **extractor** por emissora (ou domínio): lista de URLs + função de parsing.

Arquivo previsto no worker:

```
worker/investgraph_worker/ri/registry.py
worker/investgraph_worker/ri/extractors/petr4.py
worker/investgraph_worker/ri/extractors/vale3.py
worker/investgraph_worker/ri/extractors/itub4.py
worker/investgraph_worker/ri/base.py      # fetch + noise removal
```

---

## Interface base

```python
@dataclass
class ExtractedDocument:
    title: str
    canonical_url: str
    content: str
    source: str  # ri_site | pdf | cvm
    content_type: str

class RiExtractor(Protocol):
    ticker: str
    async def discover_urls(self) -> list[str]: ...
    def extract(self, url: str, body: bytes, content_type: str) -> list[ExtractedDocument]: ...
```

---

## Padrão de parsing (do FakeRadar)

Ordem de tentativa para HTML (`base.py`):

1. Remover `script`, `style`, `nav`, `footer`, `header`, `aside`, `noscript`
2. Seletores específicos do domínio (ver tabela abaixo)
3. Fallback: `main` → `article` → todos `<p>`
4. Cortar ruído por marcadores de texto (`"Política de privacidade"`, `"Cookie"`, etc.)
5. Mínimo 100 caracteres ou descartar

Para PDF:

1. `Content-Type: application/pdf` ou URL termina em `.pdf`
2. `pymupdf` ou `pdfplumber` → texto por página
3. Concatenar com `\n\n`; truncar em 50k chars se necessário

---

## MVP — três tickers

URLs são **exemplos** — validar manualmente antes de implementar; sites RI mudam com frequência.

| Ticker | Domínio | URLs iniciais (verificar) | Seletores HTML (hipótese) |
|--------|---------|---------------------------|---------------------------|
| PETR4 | `petrobras.com.br` | `/ri`, `/ri/resultados`, links PDF em listagem | `.ri-content`, `main`, links `a[href$=.pdf]` |
| VALE3 | `vale.com` | `/investidores`, `/investidores/relatorios` | `#main-content`, `article` |
| ITUB4 | `itau.com.br` | `/relacoes-com-investidores` | `.rich-text`, `main` |

### Estratégia por ticker

**PETR4:** página índice RI → seguir links relativos para releases recentes (max 5 páginas por job).

**VALE3:** idem; priorizar "Apresentações" e "Resultados".

**ITUB4:** página única com muito HTML; extractor foca em blocos de texto principal.

---

## Registry estático (MVP)

```python
REGISTRY: dict[str, type[RiExtractor]] = {
    "PETR4": Petr4Extractor,
    "VALE3": Vale3Extractor,
    "ITUB4": Itub4Extractor,
}
```

Tickers fora do registry: job `failed` com `INGEST_TICKER_UNSUPPORTED`.

---

## Fase posterior — CVM

| Fonte | URL base | Notas |
|-------|----------|-------|
| CVM consulta | `sistemas.cvm.gov.br` | Busca por CNPJ; formulários; mais frágil |
| Fatos relevantes | XML/PDF | Parser dedicado `cvm.py` |

Não misturar com extractors `ri_site` no MVP — ADR separado quando entrar.

---

## Testes

```
worker/tests/ri/test_petr4_extractor.py
```

- Fixtures HTML em `worker/tests/fixtures/ri/petr4-index.html` (snapshot salvo manualmente)
- Testes **não** batem na rede no CI
- Teste de integração opcional `@pytest.mark.live` fora do CI

---

## Ética e compliance

- `User-Agent` identificável com contato acadêmico
- Respeitar `robots.txt` (verificar; RI costuma permitir)
- Rate limit entre requests
- Não scrapear agregadores com ToS restritivo no TCC
