package parser

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type PBXRecord struct {
	CallType     string    `json:"call_type"`
	Seq          string    `json:"seq"`
	Caller       string    `json:"caller"`
	CallerStatus string    `json:"caller_status"`
	Callee       string    `json:"callee"`
	Duration     string    `json:"duration"`
	StartDate    string    `json:"start_date"`
	StartTime    string    `json:"start_time"`
	EndDate      string    `json:"end_date"`
	EndTime      string    `json:"end_time"`
	AccountCode  string    `json:"account_code"`
	Reserved     string    `json:"reserved"`
	ResultCode   string    `json:"result_code"`
	EventTime    time.Time `json:"event_time"`
	EventID      string    `json:"event_id"`
	Raw          string    `json:"raw,omitempty"`
}

func (r PBXRecord) JSON() ([]byte, error) { return json.Marshal(r) }

func ParseStream(input string, loc *time.Location) ([]PBXRecord, []error) {
	if loc == nil {
		loc = time.Local
	}
	chunks := strings.Split(input, "~~~")
	recs := make([]PBXRecord, 0, len(chunks))
	errs := []error{}
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		r, err := ParseRecord(c, loc)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		recs = append(recs, r)
	}
	return recs, errs
}

func ParseRecord(raw string, loc *time.Location) (PBXRecord, error) {
	if loc == nil {
		loc = time.Local
	}
	fields := strings.Split(strings.TrimSpace(raw), "*")
	if len(fields) < 13 {
		return PBXRecord{}, fmt.Errorf("pbx parse: expected >=13 fields got %d: %q", len(fields), raw)
	}
	for len(fields) < 13 {
		fields = append(fields, "")
	}
	r := PBXRecord{CallType: fields[0], Seq: fields[1], Caller: fields[2], CallerStatus: fields[3], Callee: fields[4], Duration: fields[5], StartDate: fields[6], StartTime: fields[7], EndDate: fields[8], EndTime: fields[9], AccountCode: fields[10], Reserved: fields[11], ResultCode: fields[12], Raw: raw}
	et, err := parseTime(r.StartDate, r.StartTime, loc)
	if err != nil {
		return PBXRecord{}, err
	}
	r.EventTime = et
	r.EventID = EventID(r.Seq, r.Caller, r.Callee, r.StartTime)
	return r, nil
}

func parseTime(d, t string, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc = time.Local
	}
	layouts := []string{"2006-01-02 15:04:05", "2006/01/02 15:04:05", "20060102 150405", "02/01/2006 15:04:05", "01/02/2006 15:04:05", "2006-01-02 15:04"}
	v := strings.TrimSpace(d) + " " + strings.TrimSpace(t)
	var last error
	for _, l := range layouts {
		if tt, err := time.ParseInLocation(l, v, loc); err == nil {
			return tt, nil
		} else {
			last = err
		}
	}
	return time.Time{}, fmt.Errorf("pbx parse time %q: %w", v, last)
}

func EventID(seq, caller, callee, startTime string) string {
	h := md5.Sum([]byte(seq + caller + callee + startTime))
	return hex.EncodeToString(h[:])
}
