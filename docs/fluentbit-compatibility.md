# Fluent Bit parser compatibility

PBX Agent accepts a named classic Fluent Bit `[PARSER]` block from `parsers.conf` for PBX CDR records. Configure it as follows:

```yaml
input:
  path: /var/log/pbx/*.log
  parser_file: ./configs/parsers.conf
  parser: pbx_cdr_parser
  record_separator: "\n"
```

`record_separator` is a PBX Agent input boundary. Production CDR logs are line-oriented, so use `"\n"`; a leading `~~~` belongs to the record content and is handled by the parser regex. A checkpoint advances only after that delimiter has been read. Any suffix after the last delimiter is re-read on the next poll, so records split by writes, polling, or a restart are not truncated.

## Supported `[PARSER]` directives

- `Name`, `Format regex`, and `Regex`
- Ruby-style named capture groups, for example `(?<caller>...)`
- `Time_Key`, `Time_Format`, `Time_Keep`, and `Time_Offset`
- `Types` for `string`, `integer`, `float`, `bool`, and `hex`
- `Skip_Empty_Values`

Named captures matching PBX fields (`call_type`, `seq`, `caller`, `caller_status`, `callee`, `duration`, start/end date/time, `account_code`, `reserved`, `result_code`) populate the normal event payload. Other captures are retained in `fields`.

This is deliberately not a replacement for Fluent Bit: JSON/LTSV/logfmt parsers, decoders, `Time_Strict`, multiline state machines, and Fluent Bit input/filter/output plugins are out of scope. Fluent Bit regexes run on the Ruby/Onigmo engine, while PBX Agent uses Go RE2; backreferences, look-arounds, and other Ruby-only syntax are rejected rather than interpreted differently. The test suite verifies every supported directive and the captured production CDR file. Fluent Bit itself defines parser `Format`, `Regex`, time options, type conversion, and empty-value behavior in its [parser configuration documentation](https://docs.fluentbit.io/manual/pipeline/parsers/configuring-parser).
