package flinksrv

import (
	"sort"
	"sync"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

// CallStats holds aggregated statistics for a time window.
type CallStats struct {
	TotalCalls  int     `json:"total_calls"`
	Connected   int     `json:"connected"`
	Failed      int     `json:"failed"`
	TotalDurSec float64 `json:"total_duration_sec"`
}

// HotItem is an extension or trunk with its call count.
type HotItem struct {
	Number string `json:"number"`
	Count  int    `json:"count"`
}

// AbnormalItem is a number associated with abnormal/failed calls.
type AbnormalItem struct {
	Number     string `json:"number"`
	FailCount  int    `json:"fail_count"`
	LastReason string `json:"last_reason"`
}

// Aggregator maintains in-memory time-windowed call statistics.
type Aggregator struct {
	mu sync.RWMutex

	// hour window: key "2006-01-02 15:00"
	hourBuckets map[string]*CallStats
	// day window: key "2006-01-02"
	dayBuckets map[string]*CallStats

	// hot extensions (caller) sliding window — key caller number
	hotExtensions map[string]int
	// abnormal numbers — key number (caller or callee)
	abnormalNumbers map[string]*abnormalEntry
	hotOutsideLines map[string]int
	failedCalls     []FailedCall
}

type FailedCall struct {
	EventID string `json:"event_id"`
	Caller  string `json:"caller"`
	Callee  string `json:"callee"`
	Reason  string `json:"reason"`
}

type abnormalEntry struct {
	failCount  int
	lastReason string
}

// NewAggregator creates an Aggregator with in-memory buckets.
func NewAggregator() *Aggregator {
	return &Aggregator{
		hourBuckets:     make(map[string]*CallStats),
		dayBuckets:      make(map[string]*CallStats),
		hotExtensions:   make(map[string]int),
		abnormalNumbers: make(map[string]*abnormalEntry),
		hotOutsideLines: make(map[string]int),
	}
}

// Ingest processes a parsed PBX record into the aggregator.
func (a *Aggregator) Ingest(rec parser.PBXRecord) {
	a.mu.Lock()
	defer a.mu.Unlock()

	hourKey := rec.EventTime.Format("2006-01-02 15:00")
	dayKey := rec.EventTime.Format("2006-01-02")

	// Duration in seconds
	dur := parser.DurationSeconds(rec.Duration)
	isConnected := rec.Connected || parser.IsConnected(rec.CallerStatus, rec.ResultCode)
	isFailed := rec.Failed || parser.IsFailed(rec.CallerStatus, rec.ResultCode)

	// Hour bucket
	hb := a.getOrCreateHour(hourKey)
	hb.TotalCalls++
	if isConnected {
		hb.Connected++
	}
	if isFailed {
		hb.Failed++
	}
	hb.TotalDurSec += dur

	// Day bucket
	db := a.getOrCreateDay(dayKey)
	db.TotalCalls++
	if isConnected {
		db.Connected++
	}
	if isFailed {
		db.Failed++
	}
	db.TotalDurSec += dur

	// Hot extensions / outside lines
	if rec.Caller != "" {
		a.hotExtensions[rec.Caller]++
	}
	if rec.Callee != "" {
		a.hotOutsideLines[rec.Callee]++
	}

	// Abnormal numbers
	if isFailed {
		reason := rec.CallerStatus
		if reason == "" {
			reason = "result:" + rec.ResultCode
		}
		a.failedCalls = append(a.failedCalls, FailedCall{EventID: rec.EventID, Caller: rec.Caller, Callee: rec.Callee, Reason: reason})
		if len(a.failedCalls) > 100 {
			a.failedCalls = a.failedCalls[len(a.failedCalls)-100:]
		}
		if rec.Caller != "" {
			entry, ok := a.abnormalNumbers[rec.Caller]
			if !ok {
				entry = &abnormalEntry{}
				a.abnormalNumbers[rec.Caller] = entry
			}
			entry.failCount++
			entry.lastReason = reason
		}
		if rec.Callee != "" {
			entry, ok := a.abnormalNumbers[rec.Callee]
			if !ok {
				entry = &abnormalEntry{}
				a.abnormalNumbers[rec.Callee] = entry
			}
			entry.failCount++
			entry.lastReason = reason
		}
	}
}

// HourStats returns stats for a specific hour key ("2006-01-02 15:00").
func (a *Aggregator) HourStats(hourKey string) *CallStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	s, ok := a.hourBuckets[hourKey]
	if !ok {
		return &CallStats{}
	}
	return s
}

// DayStats returns stats for a specific day key ("2006-01-02").
func (a *Aggregator) DayStats(dayKey string) *CallStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	s, ok := a.dayBuckets[dayKey]
	if !ok {
		return &CallStats{}
	}
	return s
}

// AllHourStats returns all hour-bucket stats.
func (a *Aggregator) AllHourStats() map[string]*CallStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make(map[string]*CallStats, len(a.hourBuckets))
	for k, v := range a.hourBuckets {
		cp := *v
		out[k] = &cp
	}
	return out
}

// AllDayStats returns all day-bucket stats.
func (a *Aggregator) AllDayStats() map[string]*CallStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make(map[string]*CallStats, len(a.dayBuckets))
	for k, v := range a.dayBuckets {
		cp := *v
		out[k] = &cp
	}
	return out
}

// TopExtensions returns the top N hottest extensions by call count.
func (a *Aggregator) TopExtensions(n int) []HotItem {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if n <= 0 {
		n = 10
	}
	sorted := sortHotItems(a.hotExtensions)
	if len(sorted) > n {
		sorted = sorted[:n]
	}
	return sorted
}

// AbnormalNumbers returns all tracked abnormal (failing) numbers.
func (a *Aggregator) TopOutsideLines(n int) []HotItem {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if n <= 0 {
		n = 10
	}
	sorted := sortHotItems(a.hotOutsideLines)
	if len(sorted) > n {
		sorted = sorted[:n]
	}
	return sorted
}

func (a *Aggregator) FailedCalls() []FailedCall {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]FailedCall, len(a.failedCalls))
	copy(out, a.failedCalls)
	return out
}

func (a *Aggregator) AbnormalNumbers() []AbnormalItem {
	a.mu.RLock()
	defer a.mu.RUnlock()
	items := make([]AbnormalItem, 0, len(a.abnormalNumbers))
	for num, entry := range a.abnormalNumbers {
		items = append(items, AbnormalItem{
			Number:     num,
			FailCount:  entry.failCount,
			LastReason: entry.lastReason,
		})
	}
	return items
}

// Reset clears all state.
func (a *Aggregator) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.hourBuckets = make(map[string]*CallStats)
	a.dayBuckets = make(map[string]*CallStats)
	a.hotExtensions = make(map[string]int)
	a.hotOutsideLines = make(map[string]int)
	a.failedCalls = nil
	a.abnormalNumbers = make(map[string]*abnormalEntry)
}

// --- helpers ---

func (a *Aggregator) getOrCreateHour(key string) *CallStats {
	s, ok := a.hourBuckets[key]
	if !ok {
		s = &CallStats{}
		a.hourBuckets[key] = s
	}
	return s
}

func (a *Aggregator) getOrCreateDay(key string) *CallStats {
	s, ok := a.dayBuckets[key]
	if !ok {
		s = &CallStats{}
		a.dayBuckets[key] = s
	}
	return s
}

func sortHotItems(m map[string]int) []HotItem {
	items := make([]HotItem, 0, len(m))
	for k, v := range m {
		items = append(items, HotItem{Number: k, Count: v})
	}
	// Sort by Count descending, then by Number ascending
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Number < items[j].Number
	})
	return items
}
