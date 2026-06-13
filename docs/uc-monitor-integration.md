# UC Monitor — 统一通信监控集成

> 本文档描述 v0.2.0 轻量 Flink 实时分析模块的使用方法，
> 涵盖架构、API、Kibana 面板导入、ES 索引模板、RabbitMQ 消费及故障排查。

---

## 架构概览

```
PBX Log ──→ Tail ──→ Parse ──→ Sink ──→ Elasticsearch (CDR 存储)
                                       └──→ RabbitMQ (流式投递)
                                                  │
                                            ┌─────┘
                                            ▼
                              ┌─────────────────────────┐
                              │  flinksrv (轻量分析模块)  │
                              │  ┌───────────────────┐  │
                              │  │ Aggregator        │  │
                              │  │  ・hourBuckets     │  │
                              │  │  ・dayBuckets      │  │
                              │  │  ・hotExtensions    │  │
                              │  │  ・abnormalNumbers │  │
                              │  └───────────────────┘  │
                              │  ┌───────────────────┐  │
                              │  │ HTTP API          │  │
                              │  │  ・POST /ingest    │  │
                              │  │  ・GET /stats      │  │
                              │  │  ・GET /hot-ext    │  │
                              │  │  ・GET /abnormal   │  │
                              │  └───────────────────┘  │
                              │  ┌───────────────────┐  │
                              │  │ AMQP Consumer     │  │
                              │  │  (RabbitMQ input)  │  │
                              │  └───────────────────┘  │
                              └─────────────────────────┘
```

### 组件说明

| 组件 | 默认端口 | 说明 |
|------|---------|------|
| `pbx-agent` Metrics | `:2112` | Prometheus 指标 |
| `pbx-agent` Web UI | `:8088` | 管理界面 |
| `pbx-agent` flinksrv | `:9090` | 实时分析 API |

---

## 启用 flinksrv

### 配置文件 (config.yaml)

```yaml
flinksrv:
  enabled: true
  addr: :9090
  rabbitmq_ingest: true
```

| 字段 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `enabled` | bool | `false` | 开启实时分析模块 |
| `addr` | string | `:9090` | HTTP 监听地址 |
| `rabbitmq_ingest` | bool | `false` | 从 RabbitMQ 自动消费 PBX 记录 |

当 `rabbitmq_ingest: true` 时，flinksrv 会自动从主输出配置的 RabbitMQ 地址
和 `pbx.cdr` 交换器绑定匿名队列消费 JSON 格式的 PBXRecord。

---

## API 参考

### POST `/api/v1/ingest`

手动推送一条 PBX 记录到聚合器。

**请求体：** PBXRecord JSON

```json
{
  "call_type": "OG",
  "seq": "42",
  "caller": "1001",
  "caller_status": "OK",
  "callee": "1002",
  "duration": "30",
  "start_date": "2026-06-13",
  "start_time": "08:00:01",
  "end_date": "2026-06-13",
  "end_time": "08:00:31",
  "account_code": "acct",
  "result_code": "0",
  "event_time": "2026-06-13T08:00:01+08:00",
  "event_id": "abc123..."
}
```

**响应：** `202 Accepted`

```json
{"status": "ok", "event_id": "abc123..."}
```

---

### GET `/api/v1/stats`

查询聚合统计。

**参数：**
| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `window` | string | `hour` | `hour`（每小时）、`day`（每日）、`all`（全部） |

**响应示例：**

```json
{
  "window": "hour",
  "hour_buckets": [
    {
      "hour": "2026-06-13 08:00",
      "total_calls": 150,
      "connected": 135,
      "failed": 15,
      "avg_duration_sec": 45.2,
      "connect_rate_pct": 90.0
    }
  ],
  "connect_rate_pct": 90.0,
  "avg_duration_sec": 45.2,
  "fail_rate_pct": 10.0
}
```

---

### GET `/api/v1/hot-extensions`

查询热点分机。

**参数：**
| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `n` | int | `10` | 返回 Top N |

**响应：**

```json
{
  "top_extensions": [
    {"number": "1001", "count": 42},
    {"number": "1002", "count": 35}
  ]
}
```

---

### GET `/api/v1/hot-outside-lines`

查询热点外线/被叫号码。

```bash
curl "http://localhost:9090/api/v1/hot-outside-lines?n=5"
```

---

### GET `/api/v1/failed-calls`

查询最近失败呼叫（最多保留 100 条）。

```bash
curl "http://localhost:9090/api/v1/failed-calls"
```

---

### GET `/api/v1/abnormal`

查询异常号码（失败呼叫最多的号码）。

**响应：**

```json
{
  "abnormal_numbers": [
    {"number": "2001", "fail_count": 5, "last_reason": "BUSY"},
    {"number": "1005", "fail_count": 3, "last_reason": "NOANSWER"}
  ]
}
```

---

## Elasticsearch 集成

### 导入索引模板

```bash
curl -X PUT "http://localhost:9200/_index_template/pbx-cdr" \
  -H "Content-Type: application/json" \
  -d @configs/es-index-template.json
```

该模板会自动应用于所有 `pbx-cdr-*` 索引，确保字段类型正确。

### 导入 Kibana 面板

```bash
curl -X POST "http://localhost:5601/api/saved_objects/_import" \
  -H "kbn-xsrf: true" \
  --form file=@configs/kibana-dashboard.ndjson
```

导入后可在 Kibana → Dashboards → "PBX Agent — 呼叫中心实时监控" 查看。

---

## Docker Compose 启动

```bash
# 启动完整环境
docker compose up --build

# 单独启动 flinksrv（如果已运行其他组件）
# 需在 config.yaml 中启用 flinksrv
```

---

## 故障排查

### flinksrv 无法启动

```
flinksrv: listen tcp :9090: bind: address already in use
```

**解决：** 修改 `config.yaml` 中 `flinksrv.addr` 为其他端口。

### RabbitMQ 消费者未收到数据

1. 确认主配置中 `outputs.rabbitmq.enabled: true`
2. 确认 `flinksrv.rabbitmq_ingest: true`
3. 检查 RabbitMQ 管理界面（`http://localhost:15672`）确认有消息进入 `pbx.cdr` 交换器

### 聚合器数据丢失

flinksrv 是 **纯内存** 聚合器，重启后数据清零。
如需持久化，请使用 Elasticsearch 存储全量 CDR + Kibana 做历史分析。

### 测试验证

```bash
# 手动推送测试记录
curl -X POST "http://localhost:9090/api/v1/ingest" \
  -H "Content-Type: application/json" \
  -d '{
    "call_type": "OG",
    "seq": "1",
    "caller": "1001",
    "caller_status": "OK",
    "callee": "2001",
    "duration": "30"
  }'

# 查询统计
curl "http://localhost:9090/api/v1/stats?window=hour"

# 查询热点
curl "http://localhost:9090/api/v1/hot-extensions?n=5"

# 查询热点外线
curl "http://localhost:9090/api/v1/hot-outside-lines?n=5"

# 查询失败呼叫
curl "http://localhost:9090/api/v1/failed-calls"

# 查询异常
curl "http://localhost:9090/api/v1/abnormal"
```
