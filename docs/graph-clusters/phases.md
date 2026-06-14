# Clusters Louvain — fases

| Fase | Entrega | Esforço |
|------|---------|---------|
| **C0** | Documentação | ✓ |
| **C1** | Script Python offline: Louvain no seed → JSON | 1 dia |
| **C2** | `GET /v1/graph/clusters` (Go chama script ou port) | 1–2 dias |
| **C3** | Cores no GraphCanvas por cluster | 1 dia |
| **C4** | Métricas na monografia (Q, concordância) | 1 dia |
| **C5** | (Opcional) Recomendação intra-cluster | 2 dias |

**Total:** ~4–5 dias.

---

## Prioridade vs LLM

| Critério | Louvain | LLM |
|----------|---------|-----|
| Alinhamento disciplina **grafos** | ⭐⭐⭐ | ⭐ |
| Impacto visual na demo | ⭐⭐⭐ (cores) | ⭐⭐ |
| Esforço implementação | médio | médio-baixo |
| Risco na apresentação | baixo | médio (API, alucinação) |

**Sugestão:** implementar **Louvain antes do LLM** se tiver uma semana; ambos cabem na monografia cap. 5–6.

---

## Ordem global dos próximos passos

```
1. Smoke test demo MVP
2. Monografia cap. 2–3 (teoria) — pode começar já
3. Louvain C1–C3 (diferencial grafos na demo)
4. Slides com storyboard
5. Experimento Jaccard vs Cosseno (tabela)
6. LLM L1–L4 (se sobrar tempo)
7. RI scraper (pós-banca ou apêndice)
```
