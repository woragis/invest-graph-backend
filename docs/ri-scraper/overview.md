# RI Scraper — Visão geral

Documentação de planejamento para ingestão de páginas **Relações com Investidores (RI)** no Invest Graph.

**Status:** planejado — implementação em espera. O motor de recomendação (Jaccard + k-NN) **não depende** desta camada.

Documentos relacionados:

| Arquivo | Conteúdo |
|---------|----------|
| [architecture.md](./architecture.md) | Runtimes, fila, fluxo de dados |
| [data-model.md](./data-model.md) | Tabelas Postgres |
| [api-and-queue-contract.md](./api-and-queue-contract.md) | HTTP + mensagens Redis |
| [extractor-registry.md](./extractor-registry.md) | Extractors por empresa/domínio |
| [phases.md](./phases.md) | Entrega faseada (W) |
| [reuse-from-fake-radar.md](./reuse-from-fake-radar.md) | Padrões do projeto FakeRadar |

---

## Problema

Ativos no grafo hoje têm metadados estáticos (ticker, tipo, risco, yield). Páginas RI trazem contexto qualitativo: releases, fatos relevantes, apresentações para investidores — o "venda o peixe" da empresa.

O scraper **enriquece o nó do ativo** sem alterar o score de recomendação colaborativa.

---

## Princípio de separação

```
Camada A — Collaborative filtering (implementado)
  holdings → Jaccard → k-NN → score
  Explicabilidade: whyUsers no grafo

Camada B — Enriquecimento RI (planejado)
  URL RI → worker → asset_documents
  Uso: cards "saiba mais", resumo LLM futuro, monografia
```

A banca deve entender que **quem recomenda é o comportamento das carteiras**, não o texto marketing da empresa.

---

## Escopo MVP (quando implementar)

- **3 tickers fixos:** PETR4, VALE3, ITUB4
- HTML via `httpx` + `BeautifulSoup` (padrão FakeRadar)
- PDF: download + extração de texto bruto (`pymupdf` ou `pdfplumber`)
- Ingestão **assíncrona** via Redis (não no request HTTP)
- Pré-popular documentos na véspera da apresentação; não depender de scrape ao vivo na demo

---

## Fontes prioritárias (Brasil)

| Fonte | Papel | Prioridade MVP |
|-------|-------|----------------|
| Site RI da emissora | Releases, perfil, linguagem comercial | Alta |
| CVM (fatos relevantes) | Documentos regulados | Média (fase W3+) |
| B3 | Metadados do ativo | Baixa (API/HTML instável) |
| Agregadores (Status Invest, etc.) | Yield, múltiplos | Evitar (ToS, bloqueio) |

---

## Referência cruzada

- Arquitetura geral: [../ARCHITECTURE.md](../ARCHITECTURE.md) §10–11
- Fases worker: [../PHASES.md](../PHASES.md) bloco **W**
- Projeto anterior com scraping: `5-topicos-avancados-em-computacao/projeto` (FakeRadar)
