# Configuration

See `configs/config.yaml` for all options. Durations use Go syntax like `2s` or `500ms`.

RabbitMQ supports durable topic exchange publication, routing key, publisher confirm enablement, retry count, and automatic reconnect. App wiring uses the reconnecting RabbitMQ sink so a broker outage at startup or after startup is retried on publish instead of permanently disabling the output.

Elasticsearch sends NDJSON Bulk requests to daily indices named `pbx-cdr-YYYY.MM.DD` and uses `_id = event_id`. Flink sends JSON records to `/ingest/pbx` when enabled.

## Failed events

Failed publish events can be persisted locally:

```yaml
outputs:
  failed_events:
    enabled: true
    file: C:/pbx-agent/state/failed-events.jsonl   # Windows
    # file: /var/lib/pbx-agent/state/failed-events.jsonl  # Linux
    max: 10000
```

The file is JSONL, one failed event per line. The Web UI exposes `/failed` to inspect, clear, and retry queued events.

## Linux defaults

On Linux, `config.Default()` uses:

- input.path: `/var/log/pbx/*.log`
- checkpoint.file: `/var/lib/pbx-agent/state/checkpoint.json`
- failed_events.file: `/var/lib/pbx-agent/state/failed-events.jsonl`

Use `configs/linux.yaml` for a ready-to-install systemd configuration.
