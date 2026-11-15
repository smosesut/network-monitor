# Monitoring & Analytics API

Endpoints served by `internal/analytics`. All require a valid login cookie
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

## `GET /api/alerts` (DRAFT, not implemented yet)

Proposed shape so the frontend can mock against it. Feedback welcome.

Query params (all optional): `active=true` (only unresolved), `device_id=<id>`.

```json
{
  "alerts": [
    {
      "id": 7,
      "device_id": 1,
      "device_name": "router1",
      "rule_name": "high_temp",
      "severity": "critical",
      "details": "cpu_temp_c = 82.0 (threshold 75)",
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
| `severity` | one of `info`, `warning`, `critical` |
| `resolved_at` | `null` while the condition is still true |
| `acknowledged_by` | username of who acknowledged it, or `null` |

## `POST /api/alerts/{id}/ack` (DRAFT)

Marks an alert acknowledged by the logged-in user. No body. Returns the updated alert.
