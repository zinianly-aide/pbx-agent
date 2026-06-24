package parser

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type PBXRecord struct {
	CallType     string         `json:"call_type"`
	Seq          string         `json:"seq"`
	Caller       string         `json:"caller"`
	CallerStatus string         `json:"caller_status"`
	Callee       string         `json:"callee"`
	Duration     string         `json:"duration"`
	DurationSec  float64        `json:"duration_sec"`
	Connected    bool           `json:"connected"`
	ConnectedInt int            `json:"connected_int"`
	Failed       bool           `json:"failed"`
	FailedInt    int            `json:"failed_int"`
	StartDate    string         `json:"start_date"`
	StartTime    string         `json:"start_time"`
	EndDate      string         `json:"end_date"`
	EndTime      string         `json:"end_time"`
	AccountCode  string         `json:"account_code"`
	Reserved     string         `json:"reserved"`
	ResultCode   string         `json:"result_code"`
	EventTime    time.Time      `json:"event_time"`
	EventID      string         `json:"event_id"`
	Fields       map[string]any `json:"fields,omitempty"`
	Raw          string         `json:"raw,omitempty"`
}

// FluentBitParserConfig is the supported subset of a Fluent Bit [PARSER]
// block. Regexes use Fluent Bit's Ruby-style named captures and are translated
// to Go's equivalent syntax before compilation.
type FluentBitParserConfig struct {
	Name               string
	Format             string
	Regex              string
	TimeKey            string
	TimeFormat         string
	TimeKeep           bool
	TimeOffset         string
	TimeSystemTimezone bool
	Types              string
	SkipEmptyValues    bool
}

// FluentBitParser parses PBX records with a named Fluent Bit parser.
type FluentBitParser struct {
	config    FluentBitParserConfig
	regex     *regexp.Regexp
	typeHints map[string]string
}

func (r PBXRecord) JSON() ([]byte, error) { return json.Marshal(r) }

// LoadFluentBitParser loads one named [PARSER] block from a classic Fluent Bit
// parsers.conf file. The parser intentionally supports the documented fields
// needed by PBX logs, not Fluent Bit's input/filter/output plugin configuration.
func LoadFluentBitParser(path, name string) (*FluentBitParser, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	configs, err := parseFluentBitParserConfig(string(b))
	if err != nil {
		return nil, fmt.Errorf("fluent bit parser file %q: %w", path, err)
	}
	for _, cfg := range configs {
		if cfg.Name == name {
			return NewFluentBitParser(cfg)
		}
	}
	return nil, fmt.Errorf("fluent bit parser %q not found", name)
}

func NewFluentBitParser(cfg FluentBitParserConfig) (*FluentBitParser, error) {
	if cfg.Name == "" {
		return nil, fmt.Errorf("fluent bit parser: Name is required")
	}
	if strings.ToLower(cfg.Format) != "regex" {
		return nil, fmt.Errorf("fluent bit parser %q: unsupported Format %q; only regex is supported", cfg.Name, cfg.Format)
	}
	if cfg.Regex == "" {
		return nil, fmt.Errorf("fluent bit parser %q: Regex is required", cfg.Name)
	}
	re, err := regexp.Compile(fluentBitRegexToGo(cfg.Regex))
	if err != nil {
		return nil, fmt.Errorf("fluent bit parser %q regex: %w", cfg.Name, err)
	}
	return &FluentBitParser{config: cfg, regex: re, typeHints: parseTypeHints(cfg.Types)}, nil
}

func parseFluentBitParserConfig(input string) ([]FluentBitParserConfig, error) {
	var configs []FluentBitParserConfig
	var current *FluentBitParserConfig
	scanner := bufio.NewScanner(strings.NewReader(input))
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.EqualFold(line, "[PARSER]") {
			configs = append(configs, FluentBitParserConfig{SkipEmptyValues: true})
			current = &configs[len(configs)-1]
			continue
		}
		if strings.HasPrefix(line, "[") {
			current = nil
			continue
		}
		if current == nil {
			continue
		}
		key, value, ok := strings.Cut(line, " ")
		if !ok {
			key, value, ok = strings.Cut(line, "\t")
		}
		if !ok {
			return nil, fmt.Errorf("line %d: expected key and value", lineNo)
		}
		setFluentBitOption(current, key, unquoteFluentBitValue(strings.TrimSpace(value)))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return configs, nil
}

func setFluentBitOption(cfg *FluentBitParserConfig, key, value string) {
	switch strings.ToLower(strings.ReplaceAll(key, "-", "_")) {
	case "name":
		cfg.Name = value
	case "format":
		cfg.Format = value
	case "regex":
		cfg.Regex = value
	case "time_key":
		cfg.TimeKey = value
	case "time_format":
		cfg.TimeFormat = value
	case "time_keep":
		cfg.TimeKeep = fluentBitBool(value)
	case "time_offset":
		cfg.TimeOffset = value
	case "time_system_timezone":
		cfg.TimeSystemTimezone = fluentBitBool(value)
	case "types":
		cfg.Types = value
	case "skip_empty_values":
		cfg.SkipEmptyValues = fluentBitBool(value)
	}
}

func unquoteFluentBitValue(value string) string {
	if len(value) >= 2 && ((value[0] == '\'' && value[len(value)-1] == '\'') || (value[0] == '"' && value[len(value)-1] == '"')) {
		return value[1 : len(value)-1]
	}
	return value
}

func fluentBitBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "on", "true", "yes", "1":
		return true
	default:
		return false
	}
}

func fluentBitRegexToGo(pattern string) string {
	pattern = strings.TrimSpace(pattern)
	if len(pattern) >= 2 && strings.HasPrefix(pattern, "/") && strings.HasSuffix(pattern, "/") {
		pattern = pattern[1 : len(pattern)-1]
	}
	return strings.ReplaceAll(pattern, "(?<", "(?P<")
}

func parseTypeHints(value string) map[string]string {
	hints := make(map[string]string)
	for _, part := range strings.Fields(value) {
		name, kind, ok := strings.Cut(part, ":")
		if ok {
			hints[canonicalFieldName(name)] = strings.ToLower(kind)
		}
	}
	return hints
}

// ParseRecord parses one complete record using the configured Fluent Bit regex.
func (p *FluentBitParser) ParseRecord(raw string, loc *time.Location) (PBXRecord, error) {
	if loc == nil {
		loc = time.Local
	}
	matches := p.regex.FindStringSubmatch(strings.TrimSpace(raw))
	if matches == nil {
		return PBXRecord{}, fmt.Errorf("fluent bit parser %q: record does not match regex", p.config.Name)
	}
	values := make(map[string]string, len(matches)-1)
	for i, name := range p.regex.SubexpNames() {
		if i == 0 || name == "" {
			continue
		}
		value := matches[i]
		if value == "" && p.config.SkipEmptyValues {
			continue
		}
		values[canonicalFieldName(name)] = value
	}
	r := PBXRecord{Raw: raw, Fields: make(map[string]any)}
	for name, value := range values {
		if !setPBXField(&r, name, value) {
			r.Fields[name] = convertFluentBitValue(value, p.typeHints[name])
		}
	}
	if len(r.Fields) == 0 {
		r.Fields = nil
	}
	if p.config.TimeKey != "" {
		key := canonicalFieldName(p.config.TimeKey)
		value, ok := values[key]
		if !ok {
			return PBXRecord{}, fmt.Errorf("fluent bit parser %q: Time_Key %q is missing", p.config.Name, p.config.TimeKey)
		}
		timeLocation := loc
		if p.config.TimeSystemTimezone {
			timeLocation = time.Local
		}
		parsed, err := parseFluentBitTime(value, p.config.TimeFormat, timeLocation, p.config.TimeOffset)
		if err != nil {
			return PBXRecord{}, fmt.Errorf("fluent bit parser %q time: %w", p.config.Name, err)
		}
		r.EventTime = parsed
		if !p.config.TimeKeep && r.Fields != nil {
			delete(r.Fields, key)
			if len(r.Fields) == 0 {
				r.Fields = nil
			}
		}
	} else {
		parsed, err := parseTime(r.StartDate, r.StartTime, loc)
		if err != nil {
			return PBXRecord{}, err
		}
		r.EventTime = parsed
	}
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

// ParseStream parses `~~~`-delimited records with a configured parser.
func (p *FluentBitParser) ParseStream(input string, loc *time.Location) ([]PBXRecord, []error) {
	return p.ParseDelimitedStream(input, "~~~", loc)
}

// ParseDelimitedStream parses records with the configured parser and separator.
func (p *FluentBitParser) ParseDelimitedStream(input, separator string, loc *time.Location) ([]PBXRecord, []error) {
	chunks := []string{input}
	if separator != "" {
		chunks = strings.Split(input, separator)
	}
	recs := make([]PBXRecord, 0, len(chunks))
	errList := []error{}
	for _, chunk := range chunks {
		if strings.TrimSpace(chunk) == "" {
			continue
		}
		r, err := p.ParseRecord(chunk, loc)
		if err != nil {
			errList = append(errList, err)
			continue
		}
		recs = append(recs, r)
	}
	return recs, errList
}

func canonicalFieldName(name string) string {
	return strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(name), "-", "_"), ".", "_"))
}

func setPBXField(r *PBXRecord, name, value string) bool {
	switch canonicalFieldName(name) {
	case "call_type", "calltype", "prefix":
		r.CallType = value
	case "seq", "sequence", "id":
		r.Seq = value
	case "caller", "src":
		r.Caller = value
	case "caller_status", "callerstatus", "status", "src_ext":
		r.CallerStatus = value
	case "callee", "dst":
		r.Callee = value
	case "duration":
		r.Duration = value
	case "start_date", "startdate":
		r.StartDate = value
	case "start_time", "starttime":
		r.StartTime = value
	case "end_date", "enddate":
		r.EndDate = value
	case "end_time", "endtime":
		r.EndTime = value
	case "account_code", "accountcode", "trunk":
		r.AccountCode = value
	case "reserved", "flag1":
		r.Reserved = value
	case "result_code", "resultcode", "flag2":
		r.ResultCode = value
	default:
		return false
	}
	return true
}

func convertFluentBitValue(value, kind string) any {
	switch kind {
	case "integer":
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			return parsed
		}
	case "float":
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	case "bool":
		return fluentBitBool(value)
	case "hex":
		if parsed, err := strconv.ParseInt(strings.TrimPrefix(value, "0x"), 16, 64); err == nil {
			return parsed
		}
	}
	return value
}

func parseFluentBitTime(value, format string, loc *time.Location, offset string) (time.Time, error) {
	if format == "" {
		return time.Time{}, fmt.Errorf("Time_Format is required when Time_Key is configured")
	}
	if offset != "" {
		seconds, err := parseUTCOffset(offset)
		if err != nil {
			return time.Time{}, err
		}
		loc = time.FixedZone(offset, seconds)
	}
	layout, err := fluentBitTimeLayout(format)
	if err != nil {
		return time.Time{}, err
	}
	parsed, err := time.ParseInLocation(layout, value, loc)
	if err != nil {
		return time.Time{}, err
	}
	return parsed, nil
}

func parseUTCOffset(value string) (int, error) {
	if len(value) != 5 || (value[0] != '+' && value[0] != '-') {
		return 0, fmt.Errorf("invalid Time_Offset %q", value)
	}
	hours, errH := strconv.Atoi(value[1:3])
	mins, errM := strconv.Atoi(value[3:5])
	if errH != nil || errM != nil || hours > 23 || mins > 59 {
		return 0, fmt.Errorf("invalid Time_Offset %q", value)
	}
	seconds := hours*3600 + mins*60
	if value[0] == '-' {
		seconds = -seconds
	}
	return seconds, nil
}

func fluentBitTimeLayout(format string) (string, error) {
	replacements := map[byte]string{'Y': "2006", 'y': "06", 'm': "01", 'd': "02", 'H': "15", 'I': "03", 'M': "04", 'S': "05", 'L': "999999999", 'z': "-0700", 'Z': "MST", 'p': "PM", '%': "%"}
	var b strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			b.WriteByte(format[i])
			continue
		}
		if i+1 == len(format) {
			return "", fmt.Errorf("invalid Time_Format %q", format)
		}
		i++
		replacement, ok := replacements[format[i]]
		if !ok {
			return "", fmt.Errorf("unsupported Time_Format directive %%%c", format[i])
		}
		b.WriteString(replacement)
	}
	return b.String(), nil
}

func ParseStream(input string, loc *time.Location) ([]PBXRecord, []error) {
	return ParseDelimitedStream(input, "~~~", loc)
}

// ParseDelimitedStream parses records separated by separator. An empty
// separator treats the input as one complete record for legacy callers.
func ParseDelimitedStream(input, separator string, loc *time.Location) ([]PBXRecord, []error) {
	if loc == nil {
		loc = time.Local
	}
	chunks := []string{input}
	if separator != "" {
		chunks = strings.Split(input, separator)
	}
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
