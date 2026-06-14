import json
import logging
import time

import psycopg
import redis

from investgraph_worker import settings
from investgraph_worker.handlers.explain import process as process_explain

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
log = logging.getLogger("investgraph-worker")


def main() -> None:
    log.info("worker starting queue=%s llm=%s", settings.REDIS_QUEUE_KEY, settings.WORKER_LLM_ENABLED)
    r = redis.from_url(settings.REDIS_URL, decode_responses=True)
    conn = psycopg.connect(settings.DATABASE_URL)

    while True:
        item = r.brpop(settings.REDIS_QUEUE_KEY, timeout=5)
        if not item:
            continue
        _, raw = item
        try:
            env = json.loads(raw)
        except json.JSONDecodeError:
            log.warning("invalid job json: %s", raw[:120])
            continue
        job_type = env.get("type")
        payload = env.get("payload") or {}
        job_id = payload.get("job_id")
        if not job_id:
            log.warning("missing job_id in %s", job_type)
            continue
        log.info("job %s type=%s", job_id, job_type)
        if job_type == "recommendation.explain":
            process_explain(conn, job_id)
        else:
            log.warning("unknown job type: %s", job_type)
        time.sleep(0.05)


if __name__ == "__main__":
    main()
