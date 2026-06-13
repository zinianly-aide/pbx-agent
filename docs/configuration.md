# Configuration

See `configs/config.yaml` for all options. Durations use Go syntax like `2s` or `500ms`.

RabbitMQ supports durable topic exchange publication, routing key, publisher confirm enablement, and retry count. Elasticsearch sends NDJSON Bulk requests to daily indices named `pbx-cdr-YYYY.MM.DD` and uses `_id = event_id`. Flink sends JSON records to `/ingest/pbx` when enabled.
