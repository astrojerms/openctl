CREATE TABLE blueprint_definitions (
    name TEXT PRIMARY KEY,
    revision TEXT NOT NULL,
    document_json TEXT NOT NULL
);
CREATE TABLE named_deployments (
    name TEXT PRIMARY KEY,
    snapshot_json TEXT NOT NULL
);
CREATE TABLE deployment_attempts (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    deployment_name TEXT NOT NULL REFERENCES named_deployments(name) ON DELETE CASCADE,
    step_id TEXT NOT NULL,
    request_id TEXT NOT NULL UNIQUE,
    actor TEXT NOT NULL,
    intent_hash TEXT NOT NULL,
    allow_destructive INTEGER NOT NULL,
    break_cluster INTEGER NOT NULL,
    associated_at TEXT NOT NULL
);
CREATE INDEX deployment_attempts_step ON deployment_attempts(deployment_name, step_id, sequence);
