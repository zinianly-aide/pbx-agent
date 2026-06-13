package flinksrv

import (
	"testing"
)

func TestConnectRate(t *testing.T) {
	if ConnectRate(nil) != 0 {
		t.Fatal("nil should return 0")
	}
	if ConnectRate(&CallStats{}) != 0 {
		t.Fatal("empty should return 0")
	}
	stats := &CallStats{TotalCalls: 100, Connected: 75}
	rate := ConnectRate(stats)
	if rate != 75.0 {
		t.Fatalf("expected 75%%, got %f", rate)
	}
}

func TestAvgDuration(t *testing.T) {
	if AvgDuration(nil) != 0 {
		t.Fatal("nil should return 0")
	}
	stats := &CallStats{TotalCalls: 4, TotalDurSec: 120}
	avg := AvgDuration(stats)
	if avg != 30.0 {
		t.Fatalf("expected 30s, got %f", avg)
	}
}

func TestFailRate(t *testing.T) {
	if FailRate(nil) != 0 {
		t.Fatal("nil should return 0")
	}
	stats := &CallStats{TotalCalls: 100, Failed: 10}
	rate := FailRate(stats)
	if rate != 10.0 {
		t.Fatalf("expected 10%%, got %f", rate)
	}
}

func TestRoundTo(t *testing.T) {
	if RoundTo(3.14159, 2) != 3.14 {
		t.Fatalf("got %f", RoundTo(3.14159, 2))
	}
	if RoundTo(3.14159, 0) != 3.0 {
		t.Fatalf("got %f", RoundTo(3.14159, 0))
	}
}

func TestTopNExtensions(t *testing.T) {
	if TopNExtensions(nil, 5) != nil {
		t.Fatal("nil input should return nil")
	}
	items := []HotItem{{"1001", 10}, {"1002", 5}}
	top := TopNExtensions(items, 1)
	if len(top) != 1 || top[0].Number != "1001" {
		t.Fatalf("got %+v", top)
	}
	top = TopNExtensions(items, 10)
	if len(top) != 2 {
		t.Fatalf("should cap at len: %d", len(top))
	}
}

func TestAbnormalByFailCount(t *testing.T) {
	if len(AbnormalByFailCount(nil)) != 0 {
		t.Fatal("nil should return nil")
	}
	items := []AbnormalItem{
		{Number: "1001", FailCount: 1},
		{Number: "1002", FailCount: 5},
		{Number: "1003", FailCount: 3},
	}
	sorted := AbnormalByFailCount(items)
	if sorted[0].Number != "1002" || sorted[0].FailCount != 5 {
		t.Fatalf("first should be 1002/5: %+v", sorted[0])
	}
	if sorted[2].Number != "1001" || sorted[2].FailCount != 1 {
		t.Fatalf("last should be 1001/1: %+v", sorted[2])
	}
	// Original should be unchanged
	if items[0].Number != "1001" {
		t.Fatal("original slice should not be modified")
	}
}

func TestHourlyVolume(t *testing.T) {
	if HourlyVolume(nil) != nil {
		t.Fatal("nil should return nil")
	}
	stats := map[string]*CallStats{
		"2026-01-02 11:00": {TotalCalls: 5},
		"2026-01-02 10:00": {TotalCalls: 3},
		"2026-01-02 09:00": {TotalCalls: 1},
	}
	vol := HourlyVolume(stats)
	if len(vol) != 3 {
		t.Fatalf("expected 3, got %d", len(vol))
	}
	if vol[0].Hour != "2026-01-02 09:00" || vol[2].Hour != "2026-01-02 11:00" {
		t.Fatalf("sort order wrong: %+v", vol)
	}
}
