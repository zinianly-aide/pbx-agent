package failedevents

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

func testRecord() parser.PBXRecord {
	r, _ := parser.ParseRecord("OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0", nil)
	return r
}

func TestNew(t *testing.T) {
	q := New("/tmp/test-failed.jsonl", 100)
	if q == nil {
		t.Fatal("New returned nil")
	}
	if q.max != 100 {
		t.Fatalf("max = %d", q.max)
	}
	if q.Path() != "/tmp/test-failed.jsonl" {
		t.Fatalf("path = %q", q.Path())
	}
}

func TestNewDefaultMax(t *testing.T) {
	q := New("/tmp/test.jsonl", 0)
	if q.max != 10000 {
		t.Fatalf("expected default 10000, got %d", q.max)
	}
}

func TestEnqueueAndList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "failed.jsonl")
	q := New(path, 100)

	r := testRecord()
	if err := q.Enqueue(r, "connection refused"); err != nil {
		t.Fatal(err)
	}

	events, err := q.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].ID != r.EventID {
		t.Fatalf("event id = %q, want %q", events[0].ID, r.EventID)
	}
	if events[0].Error != "connection refused" {
		t.Fatalf("error = %q", events[0].Error)
	}
	if events[0].Record.CallType != "OG" {
		t.Fatalf("record call_type = %q", events[0].Record.CallType)
	}
}

func TestEnqueueMultiple(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "failed.jsonl")
	q := New(path, 100)

	for i := 0; i < 5; i++ {
		r := testRecord()
		r.Seq = strings.Repeat("x", i+1)
		if err := q.Enqueue(r, "err"); err != nil {
			t.Fatal(err)
		}
	}
	events, err := q.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 5 {
		t.Fatalf("expected 5, got %d", len(events))
	}
}

func TestListEmptyNoFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.jsonl")
	q := New(path, 100)
	events, err := q.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0, got %d", len(events))
	}
}

func TestClear(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "failed.jsonl")
	q := New(path, 100)
	_ = q.Enqueue(testRecord(), "err")

	if err := q.Clear(); err != nil {
		t.Fatal(err)
	}
	events, _ := q.List()
	if len(events) != 0 {
		t.Fatalf("expected 0 after clear, got %d", len(events))
	}
}

func TestClearNoFile(t *testing.T) {
	dir := t.TempDir()
	q := New(filepath.Join(dir, "nonexistent.jsonl"), 100)
	if err := q.Clear(); err != nil {
		t.Fatalf("clear should be idempotent for missing file: %v", err)
	}
}

func TestLen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "failed.jsonl")
	q := New(path, 100)

	n, err := q.Len()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("len = %d", n)
	}

	_ = q.Enqueue(testRecord(), "err")
	_ = q.Enqueue(testRecord(), "err")

	n, err = q.Len()
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("len = %d", n)
	}
}

func TestTrim(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trim.jsonl")
	q := New(path, 3)

	for i := 0; i < 5; i++ {
		r := testRecord()
		r.Seq = strings.Repeat("x", i+1)
		_ = q.Enqueue(r, "err")
	}

	events, _ := q.List()
	if len(events) != 3 {
		t.Fatalf("expected 3 after trim, got %d", len(events))
	}
	// Should keep the LAST 3 (seq = "xxx", "xxxx", "xxxxx")
	if events[0].Record.Seq != "xxx" {
		t.Fatalf("first seq = %q", events[0].Record.Seq)
	}
}

func TestRetryAllSuccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "retry.jsonl")
	q := New(path, 100)
	_ = q.Enqueue(testRecord(), "err")
	_ = q.Enqueue(testRecord(), "err")

	publishFn := func(ctx context.Context, r parser.PBXRecord) error {
		return nil
	}
	ok, fail, err := q.RetryAll(context.Background(), publishFn)
	if err != nil {
		t.Fatal(err)
	}
	if ok != 2 || fail != 0 {
		t.Fatalf("ok=%d fail=%d", ok, fail)
	}
	// Queue should be empty
	events, _ := q.List()
	if len(events) != 0 {
		t.Fatalf("queue should be empty, got %d", len(events))
	}
}

func TestRetryAllPartial(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "retry_partial.jsonl")
	q := New(path, 100)
	r1 := testRecord()
	r1.Seq = "first"
	r2 := testRecord()
	r2.Seq = "second"
	_ = q.Enqueue(r1, "err")
	_ = q.Enqueue(r2, "err")

	calls := 0
	publishFn := func(ctx context.Context, r parser.PBXRecord) error {
		calls++
		if calls == 1 {
			return nil // first succeeds
		}
		return errors.New("still down") // second fails
	}
	ok, fail, err := q.RetryAll(context.Background(), publishFn)
	if err != nil {
		t.Fatal(err)
	}
	if ok != 1 || fail != 1 {
		t.Fatalf("ok=%d fail=%d", ok, fail)
	}
	// Queue should still have the failing event
	events, _ := q.List()
	if len(events) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(events))
	}
}

func TestRetryAllEmpty(t *testing.T) {
	dir := t.TempDir()
	q := New(filepath.Join(dir, "empty.jsonl"), 100)
	ok, fail, err := q.RetryAll(context.Background(), func(ctx context.Context, r parser.PBXRecord) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if ok != 0 || fail != 0 {
		t.Fatalf("ok=%d fail=%d", ok, fail)
	}
}

func TestConcurrency(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "concurrent.jsonl")
	q := New(path, 1000)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 10; j++ {
				_ = q.Enqueue(testRecord(), "conc")
			}
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
	events, _ := q.List()
	if len(events) != 100 {
		t.Fatalf("expected 100, got %d", len(events))
	}
}

func TestCreatesDir(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "a", "b", "c", "events.jsonl")
	q := New(nested, 100)
	if err := q.Enqueue(testRecord(), "err"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(nested); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}
