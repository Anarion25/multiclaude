CREATE TABLE projects (
    id          text PRIMARY KEY,
    name        text NOT NULL DEFAULT '',
    url         text NOT NULL DEFAULT '',
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE threads (
    id              text PRIMARY KEY,
    project_id      text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title           text NOT NULL DEFAULT '',
    url             text NOT NULL DEFAULT '',
    state           text NOT NULL,
    progress_done   integer NOT NULL DEFAULT 0,
    progress_total  integer NOT NULL DEFAULT 0,
    current_step    text NOT NULL DEFAULT '',
    summary         text NOT NULL DEFAULT '',
    needs_you       text NOT NULL DEFAULT '',
    reported_at     timestamptz NOT NULL,
    ingested_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX threads_state_idx ON threads (state);
CREATE INDEX threads_reported_idx ON threads (reported_at DESC);

CREATE TABLE thread_events (
    id              bigserial PRIMARY KEY,
    thread_id       text NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
    state           text NOT NULL,
    progress_done   integer NOT NULL,
    progress_total  integer NOT NULL,
    current_step    text NOT NULL,
    reported_at     timestamptz NOT NULL,
    UNIQUE (thread_id, reported_at)
);
