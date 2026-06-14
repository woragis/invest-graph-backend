# Clusters no grafo de similaridade — visão geral

**Objetivo acadêmico:** mostrar que perfis (conservador / moderado / arrojado) podem **emergir** do grafo G₂ sem rótulo manual — algoritmo de comunidades (Louvain).

**Ganho para disciplina de grafos:** vai além de "aresta com peso"; entra em **detecção de estrutura global**.

---

## Grafos envolvidos

| Grafo | Nós | Arestas | Uso |
|-------|-----|---------|-----|
| G₁ bipartido | U ∪ A | possui | CF + demo atual |
| G₂ similaridade | U | sim, peso = Jaccard | **Louvain aqui** |

Não rodar Louvain em G₁ (bipartido mistura usuário e ativo).

---

## Hipótese para o dataset seed

Com 10 usuários do protótipo, esperamos **~3 comunidades** alinhadas aos perfis:

- Cluster A: Ana, Elena, Iris (conservador)
- Cluster B: Bruno, Diego, Gabi, João (moderado)
- Cluster C: Carla, Felipe, Hugo (arrojado)

**Validação:** compare cluster_id Louvain vs campo `profile` — métrica ajuste rand (ARI) ou % concordância.

Se não bater 100%, **melhor para a discussão**: "rótulos manuais ≠ estrutura pura do grafo".

---

## O que mostrar na demo

1. Colorir nós de usuário no canvas por `clusterId`
2. Painel lateral: "Seu cluster: moderado (4 membros)"
3. Slide: "Perfis emergentes vs rótulos manuais"

Recomendações **não mudam** — Louvain é análise paralela.

---

## Documentos

- [louvain-approach.md](./louvain-approach.md)
- [phases.md](./phases.md)
- [api-and-ui.md](./api-and-ui.md)
