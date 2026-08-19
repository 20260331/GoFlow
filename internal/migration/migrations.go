package migration

const RulesSchema = `
CREATE TABLE IF NOT EXISTS rule_sets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    current_version INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS rule_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_set_name TEXT NOT NULL,
    version INTEGER NOT NULL,
    content BLOB NOT NULL,
    checksum TEXT NOT NULL,
    status TEXT NOT NULL,
    author TEXT NOT NULL,
    change_note TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    published_at INTEGER,
    UNIQUE(rule_set_name, version)
);
CREATE INDEX IF NOT EXISTS idx_rule_versions_name ON rule_versions(rule_set_name, version DESC);
`

const ExecutionsSchema = `
CREATE TABLE IF NOT EXISTS executions (
    id TEXT PRIMARY KEY,
    chain TEXT NOT NULL,
    rule_version INTEGER NOT NULL,
    status TEXT NOT NULL,
    input_json BLOB,
    output_json BLOB,
    error_text TEXT,
    idempotency_key TEXT,
    heartbeat_at INTEGER,
    created_at INTEGER NOT NULL,
    started_at INTEGER,
    ended_at INTEGER,
    revision INTEGER NOT NULL DEFAULT 0,
    UNIQUE(chain, idempotency_key)
);
CREATE TABLE IF NOT EXISTS node_executions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    execution_id TEXT NOT NULL,
    node_name TEXT NOT NULL,
    status TEXT NOT NULL,
    attempts INTEGER NOT NULL,
    duration_ns INTEGER NOT NULL,
    error_text TEXT,
    started_at INTEGER NOT NULL,
    ended_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_executions_status ON executions(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_node_executions_execution ON node_executions(execution_id, id);
`
