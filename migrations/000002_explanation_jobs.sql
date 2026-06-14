CREATE TABLE IF NOT EXISTS explanation_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    asset_id        UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    input_snapshot  JSONB NOT NULL,
    narrative       TEXT,
    model           TEXT,
    tokens_used     INT,
    error_message   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_explanation_jobs_user_id ON explanation_jobs(user_id);
CREATE INDEX IF NOT EXISTS idx_explanation_jobs_status ON explanation_jobs(status);
