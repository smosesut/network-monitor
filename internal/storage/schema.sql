-- Monitoring & Analytics schema (SQLite)
-- Timestamps are Unix epoch seconds (INTEGER).

-- One row per monitored device, synced from config.yml at startup.
-- `name` is the identity: it matches the `device` label Prometheus puts on
-- every reading, so alert rules can map a reading to a device_id.
-- host may change over time. Credentials are intentionally NOT stored here.
CREATE TABLE IF NOT EXISTS devices (
    id           INTEGER PRIMARY KEY,
    name         TEXT NOT NULL UNIQUE,   -- config.yml `name`, e.g. 'router1'
    host         TEXT NOT NULL,          -- config.yml `host`: IP or hostname
    mac_address  TEXT,
    device_type  TEXT NOT NULL DEFAULT 'unknown',  -- 'router', 'switch', 'pc', ...
    created_at   INTEGER NOT NULL,
    last_seen    INTEGER                 -- NULL until the device first responds
);

-- Time-series readings (temp, octets, uptime) live in Prometheus, not here.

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
    resolved_at  INTEGER,                -- NULL while the alert is active
    acknowledged_by TEXT REFERENCES users(username),  -- NULL until someone acks
    acknowledged_at INTEGER              -- NULL until someone acks
);
