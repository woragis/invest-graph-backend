# Monografia — estrutura sugerida

Documento de planejamento para o texto acadêmico do TCC (disciplina de grafos + recomendação de investimentos).

**Produto de referência:** `invest-graph` (backend Go + frontend Next.js + protótipo HTML).

---

## Título (rascunho)

*Recomendação de investimentos por collaborative filtering em grafos: similaridade de Jaccard e vizinhança k-NN em carteiras bipartidas*

---

## Estrutura de capítulos

### 1. Introdução (3–4 pág.)

- Problema: recomendação personalizada sem histórico de cliques (cold start em carteiras)
- Hipótese: investidores com carteiras parecidas são bons vizinhos para recomendar ativos
- Objetivo: modelar como grafo, calcular similaridade, recomendar com explicabilidade
- Contribuições: implementação full-stack + demo interativa + comparação de métricas

### 2. Fundamentação teórica (6–8 pág.)

| Seção | Conteúdo |
|-------|----------|
| 2.1 Sistemas de recomendação | Content-based vs collaborative; user-based vs item-based |
| 2.2 Collaborative filtering | Matriz usuário×ativo esparsa; limitações em cold start |
| 2.3 Grafos | Grafo bipartido; grafo derivado de similaridade; caminhos multi-saltos |
| 2.4 Métricas de similaridade | Jaccard (escolhida), Cosseno, Pearson — ver [jaccard-vs-metrics.md](./jaccard-vs-metrics.md) |
| 2.5 Algoritmo k-NN em grafos | Vizinhos ponderados; agregação de scores |
| 2.6 Trabalhos relacionados | Netflix prize, redes sociais, fintech (Nubank-style sem citar dados reais) |

### 3. Modelagem do problema (4–5 pág.)

- Conjuntos: usuários U, ativos A, relação possui ⊆ U×A
- Grafo bipartido G₁ = (U ∪ A, E₁)
- Grafo de similaridade G₂ = (U, E₂) com peso w(u,v) = Jaccard(carteira_u, carteira_v)
- Função de score e top-N — formalizar equações do protótipo
- Complexidade: O(|U|² · |A|) no pior caso; esparsidade

### 4. Arquitetura e implementação (5–6 pág.)

- Diagrama: Next.js → API Go → Postgres
- Separação: motor determinístico vs enriquecimento futuro (RI, LLM) — ver [../ARCHITECTURE.md](../ARCHITECTURE.md)
- Endpoints principais; seed de demonstração
- **Não** centrar o capítulo em microserviços — foco no algoritmo e no grafo

### 5. Experimentos e demonstração (4–5 pág.)

- Dataset: 10 usuários, 10 ativos (protótipo)
- Casos: Ana (conservador) vs Carla (arrojado) — recomendações distintas
- Sensibilidade a k (vizinhos) e limiar de similaridade
- Tabela comparativa Jaccard vs Cosseno no mesmo dataset — ver [jaccard-vs-metrics.md](./jaccard-vs-metrics.md)
- (Opcional) Louvain: clusters emergentes — ver [../graph-clusters/overview.md](../graph-clusters/overview.md)

### 6. Discussão (3 pág.)

- Por que grafo e não só matriz — [why-graph-not-matrix.md](./why-graph-not-matrix.md)
- Explicabilidade regulatória (CVM / suitability) em linguagem de mercado
- Limitações: escala, dados sintéticos, ausência de retorno histórico
- Trabalhos futuros: RI scraper, LLM narrativo, dados reais anonimizados

### 7. Conclusão (1–2 pág.)

---

## Figuras obrigatórias

| # | Figura | Fonte |
|---|--------|-------|
| 1 | Grafo bipartido (usuários + ativos) | Screenshot demo ou diagrama |
| 2 | Grafo de similaridade com pesos Jaccard | Screenshot com usuário selecionado |
| 3 | Fluxo do algoritmo (caixa de fluxo) | Draw.io / Mermaid |
| 4 | Arquitetura em camadas | `docs/ARCHITECTURE.md` |
| 5 | Comparativo de rankings Jaccard vs Cosseno | Tabela gerada |
| 6 | (Opcional) Dendrograma / clusters Louvain | Fase clusters |

---

## Apêndices

- A: OpenAPI resumida ou tabela de endpoints
- B: Código do núcleo Jaccard (`recommendation/service/jaccard.go`)
- C: Dados seed (usuários e holdings)

---

## Cronograma de escrita (sugestão)

| Semana | Entrega |
|--------|---------|
| 1 | Cap. 2–3 (teoria + modelagem) |
| 2 | Cap. 4–5 (implementação + experimentos) |
| 3 | Cap. 1, 6, 7 + revisão |
| 4 | Figuras, apêndices, formatação ABNT |
