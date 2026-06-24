package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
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

func TestParseDelimitedStream(t *testing.T) {
	recs, errs := ParseDelimitedStream("OG*1*a*s*b*1*20260102*030405*20260102*030406***0|IC*2*c*s*d*2*20260102*030405*20260102*030406***0|", "|", time.UTC)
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

func TestLoadFluentBitParser(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "parsers.conf")
	content := `[PARSER]
    Name              pbx_cdr
    Format            regex
    Regex             ^(?<call_type>OG|IC)\*(?<seq>[^*]+)\*(?<caller>[^*]*)\*(?<caller_status>[^*]*)\*(?<callee>[^*]*)\*(?<duration>[^*]*)\*(?<start_date>[^*]*)\*(?<start_time>[^*]*)\*(?<end_date>[^*]*)\*(?<end_time>[^*]*)\*(?<account_code>[^*]*)\*(?<reserved>[^*]*)\*(?<result_code>[^*]*)\*(?<event_time>[^*]*)$
    Time_Key          event_time
    Time_Format       %Y-%m-%dT%H:%M:%S
    Time_Keep         On
    Types             retry:integer score:float active:bool
    Skip_Empty_Values On
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	p, err := LoadFluentBitParser(path, "pbx_cdr")
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.ParseRecord("OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0*2026-06-13T08:00:01", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if r.EventTime.Format(time.RFC3339) != "2026-06-13T08:00:01Z" {
		t.Fatalf("event time = %s", r.EventTime)
	}
}

func TestFluentBitParserMapsPBXFieldsAndExtraTypes(t *testing.T) {
	p, err := NewFluentBitParser(FluentBitParserConfig{
		Name:            "pbx_cdr",
		Format:          "regex",
		Regex:           `^(?<call_type>OG)$`,
		TimeKey:         "event_time",
		TimeFormat:      "%Y-%m-%dT%H:%M:%S",
		TimeKeep:        true,
		Types:           "retry:integer score:float active:bool",
		SkipEmptyValues: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.ParseRecord("OG", time.UTC)
	if err == nil || !strings.Contains(err.Error(), "event_time") {
		t.Fatalf("expected missing Time_Key error, got %v", err)
	}

	p, err = NewFluentBitParser(FluentBitParserConfig{
		Name: "pbx_cdr", Format: "regex",
		Regex:   `^(?<call_type>OG|IC)\*(?<seq>[^*]+)\*(?<caller>[^*]+)\*(?<caller_status>[^*]+)\*(?<callee>[^*]+)\*(?<duration>[^*]+)\*(?<start_date>[^*]+)\*(?<start_time>[^*]+)\*(?<end_date>[^*]+)\*(?<end_time>[^*]+)\*(?<account_code>[^*]*)\*(?<reserved>[^*]*)\*(?<result_code>[^*]+)\*(?<event_time>[^*]+)\*(?<retry>\d+)\*(?<score>[\d.]+)\*(?<active>true|false)$`,
		TimeKey: "event_time", TimeFormat: "%Y-%m-%dT%H:%M:%S", TimeKeep: true,
		Types: "retry:integer score:float active:bool", SkipEmptyValues: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	r, err = p.ParseRecord("OG*42*1001*OK*1002*30*2026-06-13*08:00:01*2026-06-13*08:00:31*acct**0*2026-06-13T08:00:01*2*1.5*true", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if r.CallType != "OG" || r.EventTime.Format(time.RFC3339) != "2026-06-13T08:00:01Z" {
		t.Fatalf("unexpected parsed record: %+v", r)
	}
	if r.Fields["retry"] != int64(2) || r.Fields["score"] != 1.5 || r.Fields["active"] != true {
		t.Fatalf("unexpected typed fields: %#v", r.Fields)
	}
	if r.Fields["event_time"] != "2026-06-13T08:00:01" {
		t.Fatalf("Time_Keep did not retain event_time: %#v", r.Fields)
	}
}

func TestFluentBitParserErrors(t *testing.T) {
	if _, err := NewFluentBitParser(FluentBitParserConfig{Name: "json", Format: "json"}); err == nil {
		t.Fatal("expected unsupported format error")
	}
	if _, err := NewFluentBitParser(FluentBitParserConfig{Name: "bad", Format: "regex", Regex: "("}); err == nil {
		t.Fatal("expected regex error")
	}
	if _, err := LoadFluentBitParser(filepath.Join(t.TempDir(), "missing.conf"), "pbx"); err == nil {
		t.Fatal("expected missing file error")
	}
}

func TestFluentBitTimeOffset(t *testing.T) {
	got, err := parseFluentBitTime("2026-06-13 08:00:01", "%Y-%m-%d %H:%M:%S", time.UTC, "+0800")
	if err != nil {
		t.Fatal(err)
	}
	if got.UTC().Format(time.RFC3339) != "2026-06-13T00:00:01Z" {
		t.Fatalf("got %s", got.UTC())
	}
}

func TestFluentBitParserCustomSeparator(t *testing.T) {
	p, err := NewFluentBitParser(FluentBitParserConfig{Name: "simple", Format: "regex", Regex: `^(?<call_type>OG|IC)\*(?<start_date>\d{8})\*(?<start_time>\d{6})$`})
	if err != nil {
		t.Fatal(err)
	}
	recs, errs := p.ParseDelimitedStream("OG*20260102*030405|IC*20260102*030406|", "|", time.UTC)
	if len(errs) != 0 || len(recs) != 2 {
		t.Fatalf("recs=%d errs=%v", len(recs), errs)
	}
}

func TestFluentBitRegexCompatibilityMatrix(t *testing.T) {
	t.Run("Ruby named captures, slash-delimited regex, types, time keep off, and empty values", func(t *testing.T) {
		p, err := NewFluentBitParser(FluentBitParserConfig{
			Name:            "fluentbit_matrix",
			Format:          "regex",
			Regex:           `/^(?<time>[^|]+)\|(?<count>\d+)\|(?<trace>[0-9a-f]+)\|(?<label>[^|]+)\|(?<empty>.*)$/`,
			TimeKey:         "time",
			TimeFormat:      "%Y-%m-%dT%H:%M:%S.%L%z",
			TimeKeep:        false,
			Types:           "count:integer trace:hex",
			SkipEmptyValues: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.ParseRecord("2026-04-29T15:54:01.123+0800|7|ff|edge|", time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		if r.EventTime.UTC().Format(time.RFC3339Nano) != "2026-04-29T07:54:01.123Z" {
			t.Fatalf("event time = %s", r.EventTime.UTC())
		}
		if r.Fields["count"] != int64(7) {
			t.Fatalf("count = %#v", r.Fields["count"])
		}
		if r.Fields["trace"] != int64(255) || r.Fields["label"] != "edge" {
			t.Fatalf("typed/default fields = %#v", r.Fields)
		}
		if _, ok := r.Fields["time"]; ok {
			t.Fatalf("Time_Keep Off retained time: %#v", r.Fields)
		}
		if _, ok := r.Fields["empty"]; ok {
			t.Fatalf("Skip_Empty_Values On retained empty: %#v", r.Fields)
		}
	})

	t.Run("Time_System_timezone uses the configured system location", func(t *testing.T) {
		original := time.Local
		time.Local = time.FixedZone("test-zone", 8*60*60)
		defer func() { time.Local = original }()
		p, err := NewFluentBitParser(FluentBitParserConfig{
			Name: "system_timezone", Format: "regex", Regex: `^(?<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})$`,
			TimeKey: "time", TimeFormat: "%Y-%m-%d %H:%M:%S", TimeSystemTimezone: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.ParseRecord("2026-04-29 15:54:01", time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		if _, offset := r.EventTime.Zone(); offset != 8*60*60 {
			t.Fatalf("time zone offset = %d", offset)
		}
	})

	t.Run("Skip_Empty_Values Off preserves an empty capture", func(t *testing.T) {
		p, err := NewFluentBitParser(FluentBitParserConfig{
			Name: "empty_values", Format: "regex",
			Regex:           `^(?<start_date>\d{4}-\d{2}-\d{2})\|(?<start_time>\d{2}:\d{2}:\d{2})\|(?<note>.*)$`,
			SkipEmptyValues: false,
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := p.ParseRecord("2026-04-29|15:54:01|", time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		if r.Fields["note"] != "" {
			t.Fatalf("note = %#v", r.Fields["note"])
		}
	})
}

func TestSampleCDRLogWithFluentBitParser(t *testing.T) {
	p, err := LoadFluentBitParser(filepath.Join("..", "..", "configs", "parsers.conf"), "pbx_cdr_parser")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "sample-logs", "cdr.log"))
	if err != nil {
		t.Fatal(err)
	}
	recs, errs := p.ParseDelimitedStream(string(b), "\n", time.UTC)
	if len(recs) != 5 || len(errs) != 0 {
		t.Fatalf("records=%d errors=%d: %v", len(recs), len(errs), errs)
	}
	if recs[0].Seq != "8158" || recs[1].Seq != "8160" || recs[2].Seq != "8151" || recs[3].Seq != "8152" || recs[4].Seq != "8160" {
		t.Fatalf("unexpected records: %+v", recs)
	}
	if recs[0].CallType != "OG" || recs[0].Caller != "2553" || recs[0].Callee != "7406024" {
		t.Fatalf("aliases did not map first record: %+v", recs[0])
	}
	if recs[1].CallType != "IC" || recs[1].Caller != "13382097081" || recs[1].Callee != "3023" {
		t.Fatalf("aliases did not map second record: %+v", recs[1])
	}
	if recs[1].Fields["separator"] != "~~~" || recs[2].CallType != "" || recs[2].Seq != "8151" {
		t.Fatalf("marker/no-type cases did not parse: second=%+v third=%+v", recs[1], recs[2])
	}
	for _, rec := range recs {
		payload, err := rec.JSON()
		if err != nil {
			t.Fatal(err)
		}
		t.Log(string(payload))
	}
}
