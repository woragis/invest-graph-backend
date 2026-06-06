# ADR 0001: GORM + Postgres + handler/service/repository

## Status

Aceite.

## Contexto

O projeto Invest Graph precisa de API REST, persistência relacional e algoritmo de recomendação determinístico. O repositório `lingo/backend` já valida o padrão Go + GORM + camadas.

## Decisão

- **Postgres 16** como fonte de verdade
- **GORM** para ORM
- Camadas **handler → service → repository** por domínio
- Migrações SQL numeradas + AutoMigrate em dev
- `net/http` stdlib (sem Gin/Fiber)

## Consequências

- Curva de aprendizado baixa para quem conhece Lingo
- Algoritmo Jaccard fica testável em `recommendation/service`
- Sem dependência de banco de grafos nativo (Neo4j) — defensável academicamente com grafo derivado em SQL
