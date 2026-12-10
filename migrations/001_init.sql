CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS agent_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(180) NOT NULL,
    kind VARCHAR(40) NOT NULL CHECK (kind IN (
        'research','code_change','test','security_review','content_draft','maintenance'
    )),
    status VARCHAR(24) NOT NULL DEFAULT 'queued' CHECK (status IN (
        'queued','running','waiting_approval','completed','failed','cancelled'
    )),
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    result JSONB,
    error_summary TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS agent_tasks_status_created_idx
    ON agent_tasks(status, created_at ASC);
CREATE INDEX IF NOT EXISTS agent_tasks_created_idx
    ON agent_tasks(created_at DESC);
