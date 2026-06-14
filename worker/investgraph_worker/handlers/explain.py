import json
from datetime import datetime, timezone

from investgraph_worker.llm import mock as mock_llm
from investgraph_worker import settings


def process(conn, job_id: str) -> None:
    with conn.cursor() as cur:
        cur.execute(
            """
            SELECT id, status, input_snapshot
            FROM explanation_jobs
            WHERE id = %s
            """,
            (job_id,),
        )
        row = cur.fetchone()
        if not row:
            return
        _, status, snapshot_raw = row
        if status not in ("pending", "running"):
            return

        cur.execute(
            "UPDATE explanation_jobs SET status = 'running' WHERE id = %s",
            (job_id,),
        )
        conn.commit()

    try:
        snapshot = snapshot_raw if isinstance(snapshot_raw, dict) else json.loads(snapshot_raw)
        if settings.WORKER_LLM_ENABLED and settings.OPENAI_API_KEY:
            narrative, model, tokens = _openai_narrate(snapshot)
        else:
            narrative, model, tokens = mock_llm.narrate(snapshot)

        with conn.cursor() as cur:
            cur.execute(
                """
                UPDATE explanation_jobs
                SET status = 'completed',
                    narrative = %s,
                    model = %s,
                    tokens_used = %s,
                    finished_at = %s,
                    error_message = NULL
                WHERE id = %s
                """,
                (narrative, model, tokens, datetime.now(timezone.utc), job_id),
            )
        conn.commit()
    except Exception as exc:  # noqa: BLE001
        with conn.cursor() as cur:
            cur.execute(
                """
                UPDATE explanation_jobs
                SET status = 'failed',
                    error_message = %s,
                    finished_at = %s
                WHERE id = %s
                """,
                (str(exc), datetime.now(timezone.utc), job_id),
            )
        conn.commit()


def _openai_narrate(snapshot: dict) -> tuple[str, str, int]:
    import urllib.request

    payload = {
        "model": settings.OPENAI_MODEL,
        "messages": [
            {"role": "system", "content": settings.SYSTEM_PROMPT},
            {"role": "user", "content": json.dumps(snapshot, ensure_ascii=False)},
        ],
        "temperature": 0.3,
        "max_tokens": 300,
    }
    req = urllib.request.Request(
        "https://api.openai.com/v1/chat/completions",
        data=json.dumps(payload).encode("utf-8"),
        headers={
            "Content-Type": "application/json",
            "Authorization": f"Bearer {settings.OPENAI_API_KEY}",
        },
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=30) as resp:
        body = json.loads(resp.read().decode("utf-8"))
    text = body["choices"][0]["message"]["content"].strip()
    tokens = body.get("usage", {}).get("total_tokens", 0)
    return text, settings.OPENAI_MODEL, tokens
