# Louvain — abordagem técnica

Algoritmo de detecção de comunidades em grafos ponderados: maximiza modularidade Q.

---

## Onde executar

| Opção | Prós | Contras |
|-------|------|---------|
| **Python worker** (`networkx` / `python-louvain`) | Padrão acadêmico, fácil citar | Outro runtime |
| **Go** (`github.com/yourbasic/graph` + port) | Mesmo binário | Menos libs prontas |
| **On-demand API** | Demo simples | O(n²) build G₂ a cada request — OK para n=10 |

**Recomendação MVP:** endpoint Go que chama função em **Python micro-script** OU pacote Go leve; para TCC com foco em grafos, **networkx** no worker com resultado cacheado é defensável na monografia.

---

## Pipeline

```
1. Carregar todos users + holdings
2. Construir G₂: para cada par (u,v), se Jaccard(u,v) > τ, aresta (u,v, w)
   τ = 0 (como demo) ou 0.1 (grafo mais esparso)
3. Rodar Louvain(G₂)
4. Atribuir cluster_id a cada user
5. (Opcional) persistir em user_clusters (snapshot, computed_at)
```

---

## Bibliotecas Python

```python
import networkx as nx
from community import community_louvain  # python-louvain

G = nx.Graph()
for u, v, w in sim_edges:
    G.add_edge(u, v, weight=w)

partition = community_louvain.best_partition(G, weight='weight')
# partition: { user_id: cluster_int }
```

---

## Métricas para monografia

| Métrica | Uso |
|---------|-----|
| Modularidade Q | qualidade da partição |
| Número de comunidades | vs 3 perfis esperados |
| ARI / concordância | cluster vs `profile` manual |
| Silhueta (opcional) | com distância 1 - Jaccard |

---

## Alternativas citáveis

| Algoritmo | Quando mencionar |
|-----------|------------------|
| k-means em embedding | baseline não-grafo |
| Label propagation | mais simples, semi-supervisionado |
| Spectral clustering | matriz Laplaciana do G₂ |

Louvain é o sweet spot: **escala + sem k pré-definido**.

---

## Extensão futura

- Recomendar só dentro do cluster (restrito) vs global (atual) — experimento A/B na monografia
- Propagação 2-saltos restrita à comunidade
