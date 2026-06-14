# Clusters — API e UI planejadas

---

## HTTP

### `GET /v1/graph/clusters`

Resposta:

```json
{
  "algorithm": "louvain",
  "modularity": 0.42,
  "threshold": 0,
  "clusters": [
    {
      "id": 0,
      "label": "cluster-0",
      "memberCount": 3,
      "members": [
        { "userId": "uuid", "displayName": "Ana Lima", "profile": "conservador" }
      ],
      "dominantProfile": "conservador"
    }
  ],
  "assignments": {
    "uuid-an": 0,
    "uuid-br": 1
  }
}
```

### `GET /v1/users/{id}/cluster`

Cluster do usuário + vizinhos intra-cluster.

---

## UI (frontend)

| Elemento | Comportamento |
|----------|---------------|
| Cor do nó usuário | `CLUSTER_COLORS[clusterId % n]` |
| Legenda | chips por cluster no graph overlay |
| Sidebar | badge "cluster 2" abaixo do perfil |
| Filtro opcional | "mostrar só meu cluster" |

Não alterar algoritmo de recomendação na v1.

---

## Cache

- Recalcular quando holdings mudam ou nightly (scheduler)
- Tabela `cluster_snapshots (id, computed_at, modularity, assignments jsonb)`

Para demo estática: calcular no startup ou no seed.
