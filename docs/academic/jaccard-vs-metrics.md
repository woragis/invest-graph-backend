# Métricas de similaridade — Jaccard, Cosseno, Pearson

Material para monografia (cap. 2 e 5) e slide comparativo.

---

## Contexto no Invest Graph

Cada usuário u tem carteira C(u) ⊆ A (conjunto de tickers). Não há, no MVP:

- quantidades (número de ações)
- ratings explícitos (estrelas, like)
- histórico temporal

A métrica deve responder: **"quão parecidas são duas carteiras?"**

---

## Jaccard (implementada)

```
J(A, B) = |A ∩ B| / |A ∪ B|
```

| Propriedade | Valor |
|-------------|-------|
| Domínio | [0, 1] |
| Interpretação | % de overlap relativo à união |
| Sensível a tamanho? | Sim (carteira grande dilui) |
| Precisa quantidades? | Não |
| Exemplo Ana ∩ Bruno | {TESOURO, CDB} / 4 = 0.50 |

**Por que escolhemos:** máxima interpretabilidade na banca — "50% de overlap nas posições".

---

## Cosseno (alternativa — experimento na monografia)

Tratar carteira como vetor binário x ∈ {0,1}^|A|:

```
cos(A, B) = (x_A · x_B) / (||x_A|| · ||x_B||)
```

Para vetores binários, Cosseno = Jaccard **somente se** |A| = |B|. Em geral:

```
cos = |A ∩ B| / sqrt(|A| · |B|)
```

| vs Jaccard | Efeito |
|------------|--------|
| Carteira pequena vs grande | Cosseno pode ser alto com pouca interseção absoluta |
| Interpretação | Menos intuitiva para leigos |

**Experimento sugerido (cap. 5):** tabela top-5 vizinhos de Ana com Jaccard vs Cosseno; discutir se ranking muda.

Implementação opcional (1 endpoint ou script):

```go
func Cosine(a, b map[string]struct{}) float64 {
    inter := intersectionSize(a, b)
    if inter == 0 { return 0 }
    return float64(inter) / math.Sqrt(float64(len(a)*len(b)))
}
```

---

## Pearson (alternativa — só com ratings)

Correlação entre vetores de **preferências numéricas** (ex.: peso na carteira, retorno esperado, rating).

Sem ratings no dataset → **não aplicável no MVP**. Mencionar na monografia como extensão se houver pesos por ativo.

---

## Tabela resumo (para slide)

| Métrica | Dados necessários | Interpretação | No projeto |
|---------|-------------------|---------------|------------|
| Jaccard | presença/ausência | overlap / união | ✅ produção |
| Cosseno | vetor (binário ou ponderado) | ângulo entre vetores | 📊 comparativo |
| Pearson | ratings ou pesos contínuos | correlação linear | ❌ futuro |

---

## Quando a banca perguntar "por que não Cosseno?"

Resposta curta:

> "Para carteiras modeladas como conjuntos de tickers, Jaccard responde diretamente 'quantos ativos em comum versus quantos no total'. Cosseno favorece proporcionalmente carteiras de tamanhos diferentes; é útil quando há pesos ou quantidades — extensão natural do trabalho."

---

## Figura sugerida

Gráfico 2D (eixo |A∩B|, cores por Jaccard vs Cosseno) para 3 pares do dataset seed — gerar em Python/notebook ou tabela Markdown na monografia.
