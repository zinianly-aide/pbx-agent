package flinksrv

import (
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/parser"
)

func testRec(callType, seq, caller, status, callee, duration, startDate, startTime, resultCode string) parser.PBXRecord {
	r, err := parser.ParseRecord(callType+"*"+seq+"*"+caller+"*"+status+"*"+callee+"*"+duration+"*"+startDate+"*"+startTime+"*"+startDate+"*"+startTime+"*acct**"+resultCode, time.UTC)
	if err != nil {
		panic(err)
	}
	return r
}

func TestNewAggregator(t *testing.T) {
	a := NewAggregator()
	if a == nil {
		t.Fatal("NewAggregator returned nil")
	}
}

func TestIngestConnectedCall(t *testing.T) {
	a := NewAggregator()
	rec := testRec("OG", "1", "1001", "OK", "2001", "30", "2026-01-02", "10:00:00", "0")
	a.Ingest(rec)

	dayKey := "2026-01-02"
	hourKey := "2026-01-02 10:00"
	ds := a.DayStats(dayKey)
	if ds.TotalCalls != 1 || ds.Connected != 1 {
		t.Fatalf("day stats: %+v", ds)
	}
	hs := a.HourStats(hourKey)
	if hs.TotalCalls != 1 || hs.Connected != 1 || hs.TotalDurSec != 30 {
		t.Fatalf("hour stats: %+v", hs)
	}
}

func TestIngestFailedCall(t *testing.T) {
	a := NewAggregator()
	rec := testRec("IC", "2", "1002", "BUSY", "2002", "0", "2026-01-02", "11:00:00", "1")
	a.Ingest(rec)

	dayKey := "2026-01-02"
	ds := a.DayStats(dayKey)
	if ds.TotalCalls != 1 || ds.Connected != 0 || ds.Failed != 1 {
		t.Fatalf("day stats for failed: %+v", ds)
	}
}

func TestIngestMultipleMixed(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "OK", "2001", "30", "2026-01-02", "10:00:00", "0"))
	a.Ingest(testRec("IC", "2", "1002", "OK", "2002", "45", "2026-01-02", "10:30:00", "0"))
	a.Ingest(testRec("OG", "3", "1003", "BUSY", "2003", "0", "2026-01-02", "11:00:00", "1"))
	a.Ingest(testRec("IC", "4", "1004", "NOANSWER", "2004", "0", "2026-01-02", "11:00:00", "1"))

	ds := a.DayStats("2026-01-02")
	if ds.TotalCalls != 4 || ds.Connected != 2 || ds.Failed != 2 {
		t.Fatalf("day stats: %+v", ds)
	}

	// Hour buckets
	h10 := a.HourStats("2026-01-02 10:00")
	if h10.TotalCalls != 2 || h10.Connected != 2 || h10.TotalDurSec != 75 {
		t.Fatalf("hour 10 stats: %+v", h10)
	}
	h11 := a.HourStats("2026-01-02 11:00")
	if h11.TotalCalls != 2 || h11.Connected != 0 || h11.Failed != 2 {
		t.Fatalf("hour 11 stats: %+v", h11)
	}
}

func TestTopExtensions(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "OK", "2001", "10", "2026-01-02", "10:00:00", "0"))
	a.Ingest(testRec("OG", "2", "1001", "OK", "2002", "20", "2026-01-02", "10:01:00", "0"))
	a.Ingest(testRec("OG", "3", "1002", "OK", "2003", "30", "2026-01-02", "10:02:00", "0"))
	a.Ingest(testRec("OG", "4", "1003", "OK", "2004", "40", "2026-01-02", "10:03:00", "0"))

	top := a.TopExtensions(2)
	if len(top) != 2 {
		t.Fatalf("expected 2 extensions, got %d", len(top))
	}
	if top[0].Number != "1001" || top[0].Count != 2 {
		t.Fatalf("top[0] = %+v", top[0])
	}
	if top[1].Number != "1002" || top[1].Count != 1 {
		t.Fatalf("top[1] = %+v", top[1])
	}
}

func TestTopExtensionsDefaultN(t *testing.T) {
	a := NewAggregator()
	for i := 0; i < 15; i++ {
		a.Ingest(testRec("OG", "1", "1001", "OK", "2001", "10", "2026-01-02", "10:00:00", "0"))
	}
	top := a.TopExtensions(0) // should default to 10
	if len(top) != 1 {
		t.Fatalf("expected 1, got %d", len(top))
	}
}

func TestAbnormalNumbers(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "BUSY", "2001", "0", "2026-01-02", "10:00:00", "1"))
	a.Ingest(testRec("OG", "2", "1001", "FAILED", "2002", "0", "2026-01-02", "10:01:00", "1"))
	a.Ingest(testRec("IC", "3", "3001", "OK", "1001", "10", "2026-01-02", "10:02:00", "0"))

	ab := a.AbnormalNumbers()
	if len(ab) == 0 {
		t.Fatal("expected abnormal numbers")
	}
	// 1001 failed as caller twice; 2001, 2002 as callees each failed once; 3001 didn't fail
	found := false
	for _, item := range ab {
		if item.Number == "1001" && item.FailCount == 2 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 1001 with fail count 2: %+v", ab)
	}
}

func TestAllHourStats(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "OK", "2001", "30", "2026-01-02", "10:00:00", "0"))
	a.Ingest(testRec("OG", "2", "1002", "OK", "2002", "45", "2026-01-02", "11:00:00", "0"))

	hours := a.AllHourStats()
	if len(hours) != 2 {
		t.Fatalf("expected 2 hour buckets, got %d", len(hours))
	}
}

func TestAllDayStats(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "OK", "2001", "30", "2026-01-02", "10:00:00", "0"))
	a.Ingest(testRec("OG", "2", "1002", "OK", "2002", "45", "2026-01-03", "10:00:00", "0"))

	days := a.AllDayStats()
	if len(days) != 2 {
		t.Fatalf("expected 2 day buckets, got %d", len(days))
	}
}

func TestStatsForMissingKey(t *testing.T) {
	a := NewAggregator()
	hs := a.HourStats("2099-01-01 00:00")
	if hs.TotalCalls != 0 {
		t.Fatalf("expected empty stats")
	}
	ds := a.DayStats("2099-01-01")
	if ds.TotalCalls != 0 {
		t.Fatalf("expected empty day stats")
	}
}

func TestReset(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "OK", "2001", "30", "2026-01-02", "10:00:00", "0"))
	a.Reset()
	if len(a.AllHourStats()) != 0 {
		t.Fatal("expected empty after reset")
	}
}

func TestHotExtensionsSortOrder(t *testing.T) {
	items := sortHotItems(map[string]int{"1003": 1, "1001": 3, "1002": 2})
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0].Number != "1001" || items[0].Count != 3 {
		t.Fatalf("first should be 1001/3: %+v", items[0])
	}
	if items[2].Number != "1003" || items[2].Count != 1 {
		t.Fatalf("last should be 1003/1: %+v", items[2])
	}
}

func TestDurationSeconds(t *testing.T) {
	if parser.DurationSeconds("") != 0 {
		t.Fatal("empty should be 0")
	}
	if parser.DurationSeconds("30") != 30 {
		t.Fatal("30 should be 30")
	}
	if parser.DurationSeconds("00:00:14") != 14 {
		t.Fatal("00:00:14 should be 14")
	}
	if parser.DurationSeconds("01:02:03") != 3723 {
		t.Fatal("01:02:03 should be 3723")
	}
	if parser.DurationSeconds("invalid") != 0 {
		t.Fatal("invalid should be 0")
	}
	if parser.DurationSeconds("45.5") != 45.5 {
		t.Fatalf("45.5 should be 45.5, got %f", parser.DurationSeconds("45.5"))
	}
}

func TestTopOutsideLinesAndFailedCalls(t *testing.T) {
	a := NewAggregator()
	a.Ingest(testRec("OG", "1", "1001", "OK", "9001", "10", "2026-01-02", "10:00:00", "0"))
	a.Ingest(testRec("OG", "2", "1002", "BUSY", "9001", "0", "2026-01-02", "10:01:00", "1"))
	outside := a.TopOutsideLines(1)
	if len(outside) != 1 || outside[0].Number != "9001" || outside[0].Count != 2 {
		t.Fatalf("outside = %+v", outside)
	}
	failed := a.FailedCalls()
	if len(failed) != 1 || failed[0].Reason != "BUSY" {
		t.Fatalf("failed calls = %+v", failed)
	}
}
