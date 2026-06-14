# LLM narrativo — visão geral

Camada **cosmética** sobre recomendações já calculadas. O score Jaccard **nunca** passa pelo modelo.

**Mais leve que RI scraper:** sem HTTP para sites externos; uma chamada LLM com JSON estruturado.

---

## Princípio

```
┌─────────────────────┐
│ recommendation/svc  │  ← fonte da verdade (determinístico)
│ score, whyUsers     │
└──────────┬──────────┘
           │ JSON
┌──────────▼──────────┐
│ LLM (opcional)      │  ← reescreve em linguagem natural
│ narration only      │
└─────────────────────┘
```

Se o LLM falhar ou alucinar, a recomendação e o `explanation` determinístico permanecem.

---

## Casos de uso

| Caso | Entrada | Saída |
|------|---------|-------|
| Explicar 1 recomendação | user + asset + whyUsers + holdings | 2–3 parágrafos em PT |
| Comparar perfis | clusters Louvain (futuro) | "Você está no cluster conservador..." |
| Aviso regulatório | template fixo no prompt | disclaimer suitability |

**Não fazer:** "Qual ativo devo comprar?" sem JSON do motor.

---

## Por que agora (planejamento) e não RI

| | LLM narrativo | RI scraper |
|---|---------------|------------|
| Dependências | API OpenAI/Anthropic | httpx, PDF, layouts RI |
| Latência | 2–5s async | 10–60s |
| Fragilidade | prompt + JSON schema | sites que mudam |
| Valor na banca | "IA explica o grafo" | "dados enriquecidos" |
| Risco regulatório | médio (mitigável) | baixo no texto |

Ideal para **um slide** + demo opcional; RI fica como trabalho futuro documentado.

---

## Documentos

- [architecture.md](./architecture.md)
- [prompt-contract.md](./prompt-contract.md)
- [phases.md](./phases.md)
