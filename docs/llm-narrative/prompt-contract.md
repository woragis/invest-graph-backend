# LLM narrativo — contrato de prompt

Versão: `schema_version: 1`

---

## System prompt (rascunho)

```
Você explica recomendações de um sistema de collaborative filtering por grafos.

Regras:
1. Use APENAS os dados do JSON do usuário — nunca invente tickers, pessoas ou percentuais.
2. O score e os vizinhos (whyUsers) vêm do algoritmo Jaccard; não altere números.
3. Escreva em português brasileiro, tom didático, 2–3 parágrafos curtos.
4. Estruture: (a) por que o ativo aparece; (b) quem na rede influenciou; (c) como combina com a carteira atual.
5. Termine com: "Isso é uma explicação educacional do modelo, não constitui recomendação de investimento."
6. Se faltar dado, diga que não está disponível — não preencha com suposições.
```

---

## User message

```json
{ ... ExplanationInput conforme architecture.md ... }
```

---

## Saída esperada (texto puro)

Sem JSON na resposta — apenas narrative string gravada em `explanation_jobs.narrative`.

Exemplo:

> O IVVB11 foi sugerido porque investidores com carteira parecida com a sua — em especial Diego Nunes (61% de similaridade) e Bruno Melo (40%) — também possuem este ETF...
>
> Isso é uma explicação educacional do modelo, não constitui recomendação de investimento.

---

## Validação pós-LLM (opcional)

- Checar que tickers mencionados ⊆ JSON
- Checar presença do disclaimer
- Se falhar → `status: failed`, UI usa `deterministicExplanation`

---

## Mensagem Redis `recommendation.explain`

```json
{
  "schema_version": 1,
  "type": "recommendation.explain",
  "payload": {
    "job_id": "uuid",
    "user_id": "uuid",
    "ticker": "IVVB11"
  }
}
```
