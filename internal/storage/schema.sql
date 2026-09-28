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
