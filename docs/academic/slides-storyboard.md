# Slides — storyboard da apresentação (5–7 min)

Roteiro para banca. Cada slide = 30–60 segundos.

---

## Slide 1 — Título

**InvestGraph:** recomendação de investimentos por collaborative filtering em grafos

- Seu nome, orientador, data
- Logo / screenshot do grafo ao fundo

---

## Slide 2 — O problema

- "O que recomendar para quem já tem uma carteira?"
- Cold start: sem histórico de cliques
- Precisamos de algo **interpretável** (não caixa-preta)

**Fala:** não usamos propaganda da empresa (RI); usamos comportamento de pares.

---

## Slide 3 — A ideia em uma frase

> Se duas pessoas têm carteiras parecidas, o que uma tem e a outra não tem é uma boa pista.

Bullets: user-based CF · grafo bipartido · Jaccard

---

## Slide 4 — Grafo bipartido (demo ao vivo)

**Screenshot ou live:** selecionar usuário, ligar camada "Ativos"

```
Usuário ──possui──► Ativo
```

- 10 usuários, 10 ativos (seed)
- Perfis: conservador / moderado / arrojado (rótulo descritivo, **não** entra no score)

---

## Slide 5 — Similaridade Jaccard

Fórmula na tela:

```
Jaccard(A,B) = |A ∩ B| / |A ∪ B|
```

Exemplo Ana × Bruno: interseção {TESOURO, CDB} → 2/4 = **0,50**

**Demo:** sidebar com badges % ao selecionar Ana

---

## Slide 6 — k-NN e score

1. Top-k vizinhos mais similares
2. Para cada ativo dos vizinhos que o alvo não tem: `score += similaridade`
3. Top-N por score

**Demo:** painel direito com recomendações + "por quê?"

---

## Slide 7 — Por que grafo? (pergunta da banca)

Três bullets — detalhe em [why-graph-not-matrix.md](./why-graph-not-matrix.md):

1. **Explicabilidade** — caminho no grafo = explicação
2. **Esparsidade** — natural para milhões de usuários
3. **Extensibilidade** — multi-saltos, clusters (Louvain)

---

## Slide 8 — Jaccard vs Cosseno (opcional, 30s)

| | Jaccard | Cosseno |
|---|---------|---------|
| Pergunta | "Mesmos ativos?" | "Mesmos ativos com pesos?" |
| Carteira | conjunto | vetor de quantidades |

**Conclusão:** Jaccard mais interpretável para presença/ausência.

---

## Slide 9 — Arquitetura

Diagrama simples:

```
Next.js → API Go → Postgres
         (Jaccard síncrono)
```

Mencionar extensões **sem demo**: LLM narrativo, RI, Louvain

---

## Slide 10 — Troca ao vivo (clímax)

1. Selecionar **Ana** (conservador) → recomendações X
2. Selecionar **Carla** (arrojado) → recomendações Y
3. "Completamente diferentes — só pela estrutura da carteira"

---

## Slide 11 — Limitações e futuro

- Dados sintéticos (10 usuários)
- Sem retorno histórico / risco personalizado
- Futuro: clusters Louvain, narrativa LLM, documentos RI

---

## Slide 12 — Conclusão + perguntas

- Grafo + Jaccard + k-NN = recomendação auditável
- Demo: invest-graph (GitHub / local)

---

## Backup slides (não apresentar a menos que perguntem)

- B1: Equações completas do score
- B2: Comparativo Pearson (precisa ratings)
- B3: Louvain — comunidades emergentes
- B4: Arquitetura LLM (JSON in → texto out)
- B5: RI scraper (enriquecimento, não decisão)

---

## Checklist antes da banca

- [ ] `docker compose up` + `npm run dev` testados
- [ ] Seed demo carregado
- [ ] Ana e Carla com recomendações distintas verificadas
- [ ] Slides exportados PDF (fallback se rede cair)
- [ ] Gravação de tela de 2 min como backup
