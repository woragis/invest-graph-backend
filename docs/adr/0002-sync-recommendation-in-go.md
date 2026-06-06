# ADR 0002: Recomendação síncrona no Go

## Status

Aceite.

## Contexto

Collaborative filtering com Jaccard sobre dezenas/centenas de usuários é O(n²) no pior caso, mas com n < 10.000 executa em milissegundos. Um worker Python adicionaria latência e complexidade sem ganho no MVP.

## Decisão

- `GET /v1/users/{id}/recommendations` calcula Jaccard + k-NN **no request**, em `recommendation/service`
- Cache opcional em `user_similarity_cache` (fase A) para rebuild batch, não para o path síncrono inicial
- Worker Python reservado para: scraping RI, explicação LLM

## Consequências

- Demo instantânea na apresentação
- Explicabilidade no mesmo response (sem polling de job)
- Escala futura: pré-computar similaridade via scheduler quando n crescer
