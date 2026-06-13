package failedevents

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

// Event is a failed publish event persisted to disk.
type Event struct {
	ID        string           `json:"id"`
	Record    parser.PBXRecord `json:"record"`
	Error     string           `json:"error"`
	Timestamp time.Time        `json:"timestamp"`
}

// Queue is a file-backed queue for failed publish events.
// Each event is appended as one JSON line to a JSONL file.
type Queue struct {
	path string
	max  int
	mu   sync.Mutex
}

// New creates a file-backed failed-event queue.
// path: JSONL file path; max: max stored events (0 = unlimited).
func New(path string, max int) *Queue {
	if max <= 0 {
		max = 10000
	}
	return &Queue{path: path, max: max}
}

// Enqueue appends one failed event to the file.
func (q *Queue) Enqueue(rec parser.PBXRecord, pubErr string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(q.path), 0755); err != nil {
		return err
	}

	e := Event{
		ID:        rec.EventID,
		Record:    rec,
		Error:     pubErr,
		Timestamp: time.Now(),
	}
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	f, err := os.OpenFile(q.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(line); err != nil {
		return err
	}

	// If max > 0, trim oldest entries
	if q.max > 0 {
		if err := q.trimLocked(); err != nil {
			return err
		}
	}
	return nil
}

// List returns all failed events currently in the queue.
func (q *Queue) List() ([]Event, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.readAllLocked()
}

// Len returns the number of events in the queue.
func (q *Queue) Len() (int, error) {
	events, err := q.List()
	if err != nil {
		return 0, err
	}
	return len(events), nil
}

// Clear removes all events from the queue.
func (q *Queue) Clear() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	err := os.Remove(q.path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// RetryAll replays all queued events through the given publish function.
// Events that succeed are removed from the queue; failed ones remain.
// publishFn should return nil on success.
func (q *Queue) RetryAll(ctx context.Context, publishFn func(context.Context, parser.PBXRecord) error) (int, int, error) {
	q.mu.Lock()
	events, err := q.readAllLocked()
	q.mu.Unlock()
	if err != nil {
		return 0, 0, err
	}
	if len(events) == 0 {
		return 0, 0, nil
	}

	var succeeded []Event
	var failed []Event
	for _, e := range events {
		if err := publishFn(ctx, e.Record); err != nil {
			failed = append(failed, e)
		} else {
			succeeded = append(succeeded, e)
		}
	}

	// Rewrite file with only failed events
	q.mu.Lock()
	defer q.mu.Unlock()

	if err := q.rewriteLocked(failed); err != nil {
		return len(succeeded), len(failed), fmt.Errorf("rewrite after retry: %w", err)
	}
	return len(succeeded), len(failed), nil
}

// Path returns the queue's file path.
func (q *Queue) Path() string { return q.path }

// --- internal helpers ---

func (q *Queue) readAllLocked() ([]Event, error) {
	f, err := os.Open(q.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var events []Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var e Event
		if err := json.Unmarshal(line, &e); err != nil {
			// skip corrupt lines
			continue
		}
		events = append(events, e)
	}
	return events, scanner.Err()
}

func (q *Queue) trimLocked() error {
	events, err := q.readAllLocked()
	if err != nil {
		return err
	}
	if len(events) <= q.max {
		return nil
	}
	// Keep only the last q.max events
	events = events[len(events)-q.max:]
	return q.rewriteLocked(events)
}

func (q *Queue) rewriteLocked(events []Event) error {
	if len(events) == 0 {
		_ = os.Remove(q.path)
		return nil
	}
	f, err := os.Create(q.path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, e := range events {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	return nil
}
