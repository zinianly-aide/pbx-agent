package parser

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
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
	DurationSec  float64   `json:"duration_sec"`
	Connected    bool      `json:"connected"`
	ConnectedInt int       `json:"connected_int"`
	Failed       bool      `json:"failed"`
	FailedInt    int       `json:"failed_int"`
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
	r.DurationSec = DurationSeconds(r.Duration)
	r.Connected = IsConnected(r.CallerStatus, r.ResultCode)
	r.Failed = IsFailed(r.CallerStatus, r.ResultCode)
	if r.Connected {
		r.ConnectedInt = 1
	}
	if r.Failed {
		r.FailedInt = 1
	}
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

func DurationSeconds(dur string) float64 {
	dur = strings.TrimSpace(dur)
	if dur == "" {
		return 0
	}
	parts := strings.Split(dur, ":")
	if len(parts) == 3 {
		h, errH := strconv.ParseFloat(parts[0], 64)
		m, errM := strconv.ParseFloat(parts[1], 64)
		s, errS := strconv.ParseFloat(parts[2], 64)
		if errH == nil && errM == nil && errS == nil {
			return h*3600 + m*60 + s
		}
	}
	if sec, err := strconv.ParseFloat(dur, 64); err == nil {
		return sec
	}
	return 0
}

func IsConnected(status, resultCode string) bool {
	status = strings.ToUpper(strings.TrimSpace(status))
	resultCode = strings.TrimSpace(resultCode)
	return status == "OK" || status == "ANSWER" || status == "00" || resultCode == "0" || resultCode == "2"
}

func IsFailed(status, resultCode string) bool {
	status = strings.ToUpper(strings.TrimSpace(status))
	resultCode = strings.TrimSpace(resultCode)
	return status == "FAILED" || status == "BUSY" || status == "NOANSWER" || (resultCode != "" && resultCode != "0" && resultCode != "2")
}

func EventID(seq, caller, callee, startTime string) string {
	h := md5.Sum([]byte(seq + caller + callee + startTime))
	return hex.EncodeToString(h[:])
}
