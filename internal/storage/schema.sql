-- Monitoring & Analytics schema (SQLite)
-- Timestamps are Unix epoch seconds (INTEGER).

-- One row per physical device. `id` is the permanent identity;
-- mgmt_ip is the address we connect to and may change over time.
-- Device credentials are intentionally NOT stored here.
CREATE TABLE IF NOT EXISTS devices (
    id           INTEGER PRIMARY KEY,
    hostname     TEXT NOT NULL,
    mgmt_ip      TEXT NOT NULL UNIQUE,
    mac_address  TEXT,
    device_type  TEXT NOT NULL,          -- 'router', 'switch', 'pc', ...
    created_at   INTEGER NOT NULL,
    last_seen    INTEGER                 -- NULL until the device first responds
);

-- Polled numeric readings, one row per reading ("long" format) so new
-- metrics need no schema change. Counters are stored raw; rates are
-- computed when read.
CREATE TABLE IF NOT EXISTS metrics (
    id           INTEGER PRIMARY KEY,
    device_id    INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    metric_name  TEXT NOT NULL,          -- 'if_in_octets', 'cpu_temp_c', ...
    value        REAL NOT NULL,
    collected_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_metrics_device_name_time
    ON metrics (device_id, metric_name, collected_at);

-- Discrete occurrences (failed logins, port down, reboots). Kept separate
-- from metrics because they carry details rather than a numeric value.
CREATE TABLE IF NOT EXISTS events (
    id           INTEGER PRIMARY KEY,
    device_id    INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    event_type   TEXT NOT NULL,          -- 'login_failed', 'port_down', 'reboot', ...
    source_ip    TEXT,                   -- who triggered it, if applicable
    message      TEXT,                   -- raw log line / details
    occurred_at  INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_events_device_type_time
    ON events (device_id, event_type, occurred_at);

-- Dashboard users. salt and hash are raw bytes from argon2 (see internal/auth).
-- Roles are stored as text; an empty string maps to auth.EmptyRole.
CREATE TABLE IF NOT EXISTS users (
    username     TEXT PRIMARY KEY,
    salt         BLOB NOT NULL,   -- 16 random bytes
    hash         BLOB NOT NULL,   -- 32-byte argon2id output
    role         TEXT NOT NULL DEFAULT '',
    created_at   INTEGER NOT NULL
);

-- Conclusions produced by the analytics rules from metrics and events.
CREATE TABLE IF NOT EXISTS alerts (
    id           INTEGER PRIMARY KEY,
    device_id    INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    rule_name    TEXT NOT NULL,          -- 'high_temp', 'brute_force', ...
    severity     TEXT NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    details      TEXT,
    triggered_at INTEGER NOT NULL,
    resolved_at  INTEGER                 -- NULL while the alert is active
);
