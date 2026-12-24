CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    organisation_id UUID NOT NULL
        REFERENCES organisations(id) ON DELETE CASCADE,

    created_by UUID
        REFERENCES users(id) ON DELETE SET NULL,

    name VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),

    priority SMALLINT NOT NULL DEFAULT 2
        CHECK (priority BETWEEN 1 AND 3),

    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    attempts INT NOT NULL DEFAULT 0
        CHECK (attempts >= 0),

    max_attempts INT NOT NULL DEFAULT 3
        CHECK (max_attempts > 0),

    last_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (attempts <= max_attempts)
);

CREATE INDEX idx_jobs_organisation_id
    ON jobs(organisation_id);

CREATE INDEX idx_jobs_created_by
    ON jobs(created_by);

CREATE INDEX idx_jobs_status_scheduled_at
    ON jobs(status, scheduled_at);

CREATE INDEX idx_jobs_priority
    ON jobs(priority);