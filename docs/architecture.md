# Architecture

```mermaid
flowchart LR
  PBX[PBX CDR log files] --> Tail[Tail glob + rotation + checkpoint]
  Tail --> Parser[Parser OG/IC star fields]
  Parser --> JSON[PBXRecord JSON + event_id]
  JSON --> RMQ[RabbitMQ publisher confirms/retry/reconnect]
  JSON --> ES[Elasticsearch Bulk daily index]
  JSON --> Flink[Flink HTTP /ingest/pbx optional]
  RMQ -->|publish error| Failed[Local failed-events JSONL queue]
  ES -->|publish error| Failed
  Flink -->|publish error| Failed
  Failed --> Web[Web UI failed event viewer + retry]
  Parser --> Metrics[Prometheus :2112/metrics]
  Tail --> Web
  Web --> CP[Checkpoint manager]
```

Tailer selects the latest glob match, resumes from `{filename, offset}`, and resets to offset 0 when a rotated/truncated file is detected. Sinks implement the `sink.Sink` interface for extension.

RabbitMQ uses a reconnecting sink in app wiring so broker startup outages or transient connection failures do not permanently disable RabbitMQ publishing. Failed publish attempts are persisted as JSONL and can be inspected or replayed from the Web UI.
