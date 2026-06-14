import os

DATABASE_URL = os.getenv(
    "DATABASE_URL",
    "postgres://investgraph:investgraph@postgres:5432/investgraph?sslmode=disable",
)
REDIS_URL = os.getenv("REDIS_URL", "redis://redis:6379/0")
REDIS_QUEUE_KEY = os.getenv("REDIS_QUEUE_KEY", "investgraph:jobs")
WORKER_LLM_ENABLED = os.getenv("WORKER_LLM_ENABLED", "0").lower() in ("1", "true", "yes")
OPENAI_API_KEY = os.getenv("OPENAI_API_KEY", "")
OPENAI_MODEL = os.getenv("OPENAI_MODEL", "gpt-4o-mini")

SYSTEM_PROMPT = """Você é um assistente educacional de investimentos.
Não dê aconselhamento financeiro personalizado.
Baseie-se APENAS no JSON fornecido — não invente tickers, yields, vizinhos ou scores.
Escreva em português brasileiro, 2–4 frases claras.
Inclua ao final que isto não constitui recomendação de investimento.
O LLM é camada de linguagem natural sobre decisão já tomada pelo grafo; não substitui Jaccard."""
