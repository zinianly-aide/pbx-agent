# Sink Delivery Observability Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Make Elasticsearch and Flink delivery success/failure independently observable and reject Elasticsearch Bulk item failures.

**Architecture:** `sink.Multi` will expose one result per configured sink while retaining its existing aggregate `Publish` API. The app records per-sink Prometheus counters from those results and preserves failed-event persistence for any partial failure. Elasticsearch validates `errors` and item status in every successful HTTP Bulk response.

**Tech Stack:** Go 1.24, Elasticsearch Bulk JSON API, Prometheus client.

---

### Task 1: Return individual sink results

**Files:**
- Modify: `internal/sink/sink.go`
- Test: `internal/sink/sink_test.go`

1. Add a result type and `PublishResults` method.
2. Preserve aggregate error behavior in `Publish`.
3. Test all-success and partial-failure result sets.

### Task 2: Validate Elasticsearch Bulk item errors

**Files:**
- Modify: `internal/sink/sink.go`
- Test: `internal/sink/sink_test.go`

1. Parse `errors` and `items` from each 2xx Bulk response.
2. Return an error including operation, status, and reason for rejected items.
3. Test successful, item-failure, malformed, and HTTP-failure responses.

### Task 3: Record per-sink delivery metrics

**Files:**
- Modify: `internal/metrics/metrics.go`
- Modify: `internal/app/app.go`
- Test: `internal/metrics/metrics_test.go`
- Test: `internal/app/app_test.go`

1. Add labeled success/failure counters by sink.
2. Increment them from actual result values, not configured outputs.
3. Keep failed-event queuing when any sink fails.

### Task 4: Verify

**Files:**
- Modify: `docs/configuration.md`

1. Document exact metrics and ES readback requirements.
2. Run package tests, full suite, build, and diff checks.
