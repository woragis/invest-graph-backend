# Por que grafo e não matriz?

Argumento central para monografia, slides e defesa oral.

---

## Modelo matricial clássico

Matriz R de dimensão |U| × |A|:

- R[u,a] = 1 se u possui a, 0 caso contrário (ou peso, rating)

Collaborative filtering: similaridade entre linhas (usuários) ou colunas (ativos).

**Funciona** em escala pequena. O projeto tem 10×10 — matriz caberia em um slide.

---

## Por que ainda assim usar grafo?

### 1. Explicabilidade nativa

Na matriz, a explicação é uma linha de números.

No grafo, a explicação é um **caminho visual**:

```
Eu → similar 73% com Diego → Diego possui IVVB11 → recomendo IVVB11
```

Reguladores e usuários entendem caminhos; a demo do InvestGraph **é** a explicação.

### 2. Estruturas heterogêneas

Dois tipos de nó (usuário, ativo) e dois tipos de aresta (possui, similar):

- Matriz só codifica possui
- Similaridade usuário–usuário é **derivada** — no grafo vira aresta explícita com peso

Isso prepara extensões (Louvain no G₂, PageRank, label propagation) sem refatorar o modelo mental.

### 3. Esparsidade e escala

|U| = 10⁷, |A| = 10⁴ → matriz densa teórica 10¹¹; na prática ~99,99% zeros.

Listas de adjacência / arestas esparsas:

- memória O(|E|) em vez de O(|U|·|A|)
- vizinhança O(grau) em vez de varrer coluna inteira

Para a banca: "Nubank-scale" como argumento de **design**, mesmo com demo pequena.

### 4. Propagação multi-saltos

Matriz user-based clássica: só vizinhos diretos.

No grafo:

- 2 saltos: amigos de amigos
- útil para carteiras com poucos ativos (poucos vizinhos diretos com Jaccard > 0)

Não implementado no MVP; citar como **trabalho futuro** na monografia.

### 5. Detecção de comunidades

Louvain / label propagation no grafo G₂ revelam perfis **emergentes** (conservador/moderado/arrojado) sem rótulo manual — ver [../graph-clusters/overview.md](../graph-clusters/overview.md).

Matriz não oferece visão topológica de clusters sem pipeline extra.

---

## Contra-argumentos honestos (incluir na Discussão)

| Crítica | Resposta |
|---------|----------|
| "Com 10 usuários matriz basta" | Sim na demo; grafo é modelagem para escala e extensão |
| "Neo4j seria melhor" | Postgres + algoritmo em Go basta; grafo é **lógico**, não obrigatoriamente banco de grafos |
| "Deep learning supera CF" | Precisa massa de dados e perde interpretabilidade |

---

## Frase para slide 7

> O grafo não é só uma visualização bonita — é o modelo que une carteiras, similaridade e explicação no mesmo objeto matemático.
