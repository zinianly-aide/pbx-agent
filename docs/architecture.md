# Architecture

```mermaid
flowchart LR
  PBX[PBX CDR log files] --> Tail[Tail glob + rotation + checkpoint]
  Tail --> Parser[Parser OG/IC star fields]
  Parser --> JSON[PBXRecord JSON + event_id]
  JSON --> RMQ[RabbitMQ publisher confirms/retry]
  JSON --> ES[Elasticsearch Bulk daily index]
  JSON --> Flink[Flink HTTP /ingest/pbx optional]
  Parser --> Metrics[Prometheus :2112/metrics]
  Tail --> Web[Gin HTMX Web UI]
  Web --> CP[Checkpoint manager]
```

Tailer selects the latest glob match, resumes from `{filename, offset}`, and resets to offset 0 when a rotated/truncated file is detected. Sinks implement the `sink.Sink` interface for extension.
