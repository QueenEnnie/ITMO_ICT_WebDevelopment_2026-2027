BEGIN;

CREATE TABLE newspapers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    publication_index VARCHAR(40) NOT NULL UNIQUE,
    editor_last_name VARCHAR(100) NOT NULL,
    editor_first_name VARCHAR(100) NOT NULL,
    editor_middle_name VARCHAR(100),
    current_price NUMERIC(12, 2) NOT NULL CHECK (current_price >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE issues (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    newspaper_id BIGINT NOT NULL
        REFERENCES newspapers(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    issue_date DATE NOT NULL,
    UNIQUE (newspaper_id, issue_date)
);

CREATE TABLE printing_houses (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    address TEXT NOT NULL,
    closed_at TIMESTAMPTZ
);

CREATE TABLE post_offices (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    number VARCHAR(40) NOT NULL UNIQUE,
    address TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE demands (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    issue_id BIGINT NOT NULL
        REFERENCES issues(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    post_office_id BIGINT NOT NULL
        REFERENCES post_offices(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    UNIQUE (issue_id, post_office_id)
);

CREATE TABLE print_runs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    issue_id BIGINT NOT NULL
        REFERENCES issues(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    printing_house_id BIGINT NOT NULL
        REFERENCES printing_houses(id)
        ON DELETE RESTRICT ON UPDATE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'planned'
        CHECK (status IN ('planned', 'printed', 'cancelled'))
);

CREATE TABLE allocations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    print_run_id BIGINT NOT NULL
        REFERENCES print_runs(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    demand_id BIGINT NOT NULL
        REFERENCES demands(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'planned'
        CHECK (status IN ('planned', 'dispatched')),
    dispatched_at TIMESTAMPTZ,
    UNIQUE (print_run_id, demand_id),
    CONSTRAINT allocation_dispatch_consistency CHECK (
        (status = 'dispatched' AND dispatched_at IS NOT NULL)
        OR
        (status = 'planned' AND dispatched_at IS NULL)
    )
);

CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'reader'
        CHECK (role IN ('reader', 'operator')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE access_tokens (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT token_expiration_order CHECK (expires_at > created_at)
);

CREATE INDEX demands_post_office_idx ON demands(post_office_id);
CREATE INDEX print_runs_issue_idx ON print_runs(issue_id);
CREATE INDEX print_runs_printing_house_idx ON print_runs(printing_house_id);
CREATE INDEX allocations_demand_idx ON allocations(demand_id);
CREATE INDEX access_tokens_user_idx ON access_tokens(user_id);
CREATE INDEX access_tokens_expiration_idx ON access_tokens(expires_at);

COMMIT;
