package parser

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseRecord(t *testing.T) {
	r, err := ParseRecord("OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.EventID != EventID("42", "1001", "1002", "08:00:01") {
		t.Fatal("bad event id")
	}
	if r.CallType != "OG" || r.Callee != "1002" {
		t.Fatalf("bad record %+v", r)
	}
	if r.Caller != "1001" || r.CallerStatus != "OK" {
		t.Fatalf("bad caller fields %+v", r)
	}
	if r.Duration != "30" {
		t.Fatalf("bad duration %q", r.Duration)
	}
	if r.DurationSec != 30 {
		t.Fatalf("bad duration_sec %v", r.DurationSec)
	}
	if r.AccountCode != "acct" {
		t.Fatalf("bad account code %q", r.AccountCode)
	}
	if r.ResultCode != "0" {
		t.Fatalf("bad result code %q", r.ResultCode)
	}
}

func TestParseStream(t *testing.T) {
	recs, errs := ParseStream("OG*1*a*s*b*1*20260102*030405*20260102*030406***0~~~\nIC*2*c*s*d*2*2026/01/02*03:04:05*2026/01/02*03:04:07***0", nil)
	if len(errs) != 0 || len(recs) != 2 {
		t.Fatalf("recs=%d errs=%v", len(recs), errs)
	}
}

func TestParseError(t *testing.T) {
	_, err := ParseRecord("OG*too-short", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseStreamAllErrors(t *testing.T) {
	recs, errs := ParseStream("too-short~~~also-short", nil)
	if len(recs) != 0 {
		t.Fatalf("expected 0 records, got %d", len(recs))
	}
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(errs), errs)
	}
}

func TestParseStreamEmptyInput(t *testing.T) {
	recs, errs := ParseStream("", nil)
	if len(recs) != 0 || len(errs) != 0 {
		t.Fatalf("empty: recs=%d errs=%v", len(recs), errs)
	}
}

func TestParseStreamWhitespaceOnly(t *testing.T) {
	recs, errs := ParseStream("  \n  ", nil)
	if len(recs) != 0 || len(errs) != 0 {
		t.Fatalf("whitespace: recs=%d errs=%v", len(recs), errs)
	}
}

func TestParseStreamMixed(t *testing.T) {
	recs, errs := ParseStream("OG*1*a*s*b*1*20260102*030405*20260102*030406***0~~~bad~~~IC*2*c*s*d*2*2026/01/02*03:04:05*2026/01/02*03:04:07***0", nil)
	if len(recs) != 2 {
		t.Fatalf("expected 2 records, got %d", len(recs))
	}
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(errs), errs)
	}
}

func TestParseTimeFormats(t *testing.T) {
	cases := []struct {
		date, time string
		want       string
	}{
		{"2006-01-02", "15:04:05", "2006-01-02 15:04:05"},
		{"2006/01/02", "15:04:05", "2006-01-02 15:04:05"},
		{"20060102", "150405", "2006-01-02 15:04:05"},
		{"02/01/2006", "15:04:05", "2006-01-02 15:04:05"},
		// Ambiguous slash dates are interpreted using the first matching supported layout: DD/MM/YYYY.
		{"01/02/2006", "15:04:05", "2006-02-01 15:04:05"},
		{"2006-01-02", "15:04", "2006-01-02 15:04:00"},
	}
	for _, c := range cases {
		tt, err := parseTime(c.date, c.time, time.UTC)
		if err != nil {
			t.Errorf("parseTime(%q,%q): %v", c.date, c.time, err)
			continue
		}
		got := tt.Format("2006-01-02 15:04:05")
		if got != c.want {
			t.Errorf("parseTime(%q,%q) = %q, want %q", c.date, c.time, got, c.want)
		}
	}
}

func TestParseTimeBad(t *testing.T) {
	_, err := parseTime("not-a-date", "not-a-time", time.UTC)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseTimeNilLocation(t *testing.T) {
	tt, err := parseTime("2026-01-02", "15:04:05", nil)
	if err != nil {
		t.Fatal(err)
	}
	if tt.IsZero() {
		t.Fatal("time is zero")
	}
}

func TestParseRecordMinFields(t *testing.T) {
	r, err := ParseRecord("OG*1*2*3*4*5*2026-01-02*15:04:05*2026-01-02*15:04:06*10*11*12", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.CallType != "OG" {
		t.Fatalf("call_type = %q", r.CallType)
	}
}

func TestParseRecordExtraFields(t *testing.T) {
	r, err := ParseRecord("OG*1*2*3*4*5*2026-01-02*15:04:05*2026-01-02*15:04:06*10*11*12*extra", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Raw == "" {
		t.Fatal("expected raw field")
	}
}

func TestParseRecordWithLocation(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	r, err := ParseRecord("OG*1*2*3*4*5*2026-01-02*15:04:05*2026-01-02*15:04:06*10*11*12", loc)
	if err != nil {
		t.Fatal(err)
	}
	if r.EventTime.Location().String() != "Asia/Shanghai" {
		t.Fatalf("location = %s", r.EventTime.Location())
	}
}

func TestParseStreamNilLocation(t *testing.T) {
	recs, errs := ParseStream("OG*1*2*3*4*5*2026-01-02*15:04:05*2026-01-02*15:04:06*10*11*12", nil)
	if len(errs) != 0 || len(recs) != 1 {
		t.Fatalf("recs=%d errs=%v", len(recs), errs)
	}
}

func TestJSONOutput(t *testing.T) {
	r, _ := ParseRecord("OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0", nil)
	b, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var decoded PBXRecord
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.CallType != "OG" || decoded.Seq != "42" {
		t.Fatalf("bad json roundtrip: %+v", decoded)
	}
	if decoded.EventID == "" {
		t.Fatal("missing event_id in json")
	}
}

func TestEventID(t *testing.T) {
	id1 := EventID("1", "1001", "1002", "08:00:01")
	id2 := EventID("1", "1001", "1002", "08:00:01")
	id3 := EventID("2", "1001", "1002", "08:00:01")
	if id1 != id2 {
		t.Fatal("deterministic id failed")
	}
	if id1 == id3 {
		t.Fatal("different inputs should produce different ids")
	}
	if len(id1) != 32 {
		t.Fatalf("expected 32 hex chars, got %d: %s", len(id1), id1)
	}
}

func TestPBXRecordRawPreserved(t *testing.T) {
	input := "OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0"
	r, _ := ParseRecord(input, nil)
	if r.Raw != input {
		t.Fatalf("raw = %q, want %q", r.Raw, input)
	}
}

func TestParseRecordBlankFields(t *testing.T) {
	r, err := ParseRecord("OG*1*****2026-01-02*15:04:05*2026-01-02*15:04:06***0", nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Caller != "" || r.Callee != "" {
		t.Fatalf("expected blank caller/callee: %+v", r)
	}
}

func TestParseStress(t *testing.T) {
	// Generate many records
	var parts []string
	for i := 0; i < 100; i++ {
		parts = append(parts, "OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0")
	}
	input := strings.Join(parts, "~~~")
	recs, errs := ParseStream(input, nil)
	if len(errs) != 0 {
		t.Fatalf("got %d errors", len(errs))
	}
	if len(recs) != 100 {
		t.Fatalf("expected 100 records, got %d", len(recs))
	}
}

func TestDurationSecondsFormats(t *testing.T) {
	if DurationSeconds("00:00:14") != 14 {
		t.Fatal("expected 14 seconds")
	}
	if DurationSeconds("01:02:03") != 3723 {
		t.Fatal("expected 3723 seconds")
	}
	if DurationSeconds("12.5") != 12.5 {
		t.Fatal("expected decimal seconds")
	}
	if DurationSeconds("bad") != 0 {
		t.Fatal("bad duration should be 0")
	}
}
