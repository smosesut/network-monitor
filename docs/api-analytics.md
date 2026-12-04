# Monitoring & Analytics API

Endpoints served by `internal/devices` and `internal/alerts`. All require a valid login cookie
(`/api/login` first); unauthenticated requests get `401`.
Timestamps are RFC3339 UTC strings. Nullable fields are always present and set to `null`.

## `GET /api/devices` (implemented)

Devices come from `config.yml` and are synced into SQLite at startup.
`name` matches the `device` label on Prometheus metrics, so the frontend can use it
to query e.g. `/api/metrics/v1/query?query=device_cpu_temp_c{device="<name>"}`
(exact metric names: check the Prometheus UI, since OTel names like `device.cpu_temp_c` get translated).

```json
{
  "devices": [
    {
      "id": 1,
      "name": "router1",
      "host": "192.168.1.1",
      "type": "router",
      "mac_address": null,
      "created_at": "2026-11-15T17:11:52Z",
      "last_seen": null
    }
  ]
}
```

| Field | Notes |
|---|---|
| `type` | from config `type:`; `"unknown"` if omitted |
| `last_seen` | `null` until the device has responded to a poll (not wired yet) |

## `GET /api/alerts` (implemented)

Newest first. Query param (optional): `active=true` returns only unresolved alerts.

Alert **rules live in `deploy/prometheus/rules.yml`** and are evaluated by Prometheus.
Prometheus pushes firing/resolved alerts to network-monitor's internal receiver
(see below), which records them here. A device gets at most one active alert per rule.
Current rules:

| `rule_name` | severity | fires when |
|---|---|---|
| `HighCPULoad` | `warning` | `device_cpu_load_1m > 80` for 1 minute |
| `CriticalCPULoad` | `critical` | `device_cpu_load_1m > 95` for 30 seconds |
| `HighMemoryUsage` | `warning` | `device_mem_usage_pct > 80` for 5 minutes |
| `CriticalMemoryUsage` | `critical` | `device_mem_usage_pct > 95` for 2 minutes |

Above 95% a device has **both** alerts active; the frontend can show the highest severity.

Why this endpoint when Prometheus alerts are already available through `/api/metrics/alerts`?
Prometheus only knows what is firing *right now*. This table keeps the **history**
(resolved alerts) and **who acknowledged** each one.

```json
{
  "alerts": [
    {
      "id": 7,
      "device_id": 1,
      "device_name": "router1",
      "rule_name": "HighCPULoad",
      "severity": "warning",
      "details": "router1 CPU load is 91.5% (threshold 80%).",
      "triggered_at": "2026-11-15T17:20:00Z",
      "resolved_at": null,
      "acknowledged_by": null,
      "acknowledged_at": null
    }
  ]
}
```

| Field | Notes |
|---|---|
| `rule_name` | the `alert:` name from `rules.yml` |
| `severity` | one of `info`, `warning`, `critical` (the rule's `severity` label) |
| `details` | the rule's `description` annotation |
| `resolved_at` | `null` while Prometheus says the alert is still firing |
| `acknowledged_by` | username of who acknowledged it, or `null` |

## `POST /api/alerts/{id}/ack` (implemented)

Marks an alert acknowledged by the logged-in user (any role). No body.

| Status | When |
|---|---|
| `200` | acked; body is the updated alert (same shape as one item above) |
| `400` | `{id}` isn't a number |
| `404` | no such alert |
| `409` | alert is already resolved, or someone already acked it (first ack wins; `message` says who) |

## Internal: `POST /api/v2/alerts` (Prometheus only)

Not for the frontend. network-monitor implements the Alertmanager v2 push API on
`server.alert_port` (default `9093`), a separate port that isn't published by compose
and has no auth. Prometheus is pointed at it in `deploy/prometheus/config.yml`
(`alerting:`). Alerts need `alertname` and `device` labels (`device` must match a
device `name` in config.yml); others are skipped and logged.

### Adding an alert
Add a rule to `deploy/prometheus/rules.yml`. No Go changes needed. Keep the `device`
label (it comes from the metric) and set `labels.severity` and `annotations.description`.
For another severity level of the same metric, use a **new alert name** (like
`CriticalCPULoad`), not the same name with a different severity: the receiver keeps
one active row per device + alert name.
