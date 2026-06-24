# Fluent Bit-Compatible Parsing Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Allow PBX Agent to use a named Fluent Bit `parsers.conf` regex parser and safely tail records split across file reads.

**Architecture:** Add parser-file settings to `input`, load one named `[PARSER]` block at startup, translate Fluent Bit/Ruby named captures to Go regular expressions, and map captures into `PBXRecord` plus an extensible fields map. Tailer checkpoint advancement will stop at the last complete configured separator, so the next poll re-reads any incomplete suffix.

**Tech Stack:** Go 1.24, standard library regexp/time packages, existing YAML configuration.

---

### Task 1: Configure the parser and record boundary

**Files:**
- Modify: `internal/config/config.go`
- Test: `internal/config/config_test.go`
- Modify: `configs/config.yaml`

1. Add `parser_file`, `parser`, and `record_separator` to `InputConfig`; default the separator to `~~~`.
2. Test YAML decoding and defaults.
3. Document each option in the sample configuration.

### Task 2: Load and execute Fluent Bit parser definitions

**Files:**
- Modify: `internal/parser/parser.go`
- Test: `internal/parser/parser_test.go`

1. Add a failing test for selecting a `[PARSER]` block by `Name` and parsing a Ruby-style named-capture regex.
2. Implement the supported `regex` format, `Time_Key`, `Time_Format`, `Time_Keep`, `Types`, and `Skip_Empty_Values` behavior.
3. Map canonical PBX capture names to `PBXRecord`; preserve other captures in `fields`.
4. Add error tests for missing parser name, unsupported formats, invalid regular expressions, and invalid timestamps.

### Task 3: Avoid committing partial tail records

**Files:**
- Modify: `internal/tail/tail.go`
- Test: `internal/tail/tail_test.go`

1. Add a failing test where the first poll has no separator, asserting no handler call and no checkpoint advancement.
2. Add a second poll that completes the record and assert the complete record is delivered once with the correct offset.
3. Preserve legacy tail behavior when no separator is configured.

### Task 4: Wire the selected parser into the application

**Files:**
- Modify: `internal/app/app.go`
- Test: `internal/app/app_test.go`

1. Load the named parser before starting background services.
2. Route received complete records through it; retain the existing fixed PBX parser when no parser file is configured.
3. Pass the configured separator to the tailer and verify application-level parsing with a temporary parser file.

### Task 5: Document the supported compatibility contract

**Files:**
- Create: `configs/parsers.conf`
- Create: `docs/fluentbit-compatibility.md`
- Modify: `README.md`

1. Provide a working PBX CDR `[PARSER]` example.
2. State the exact supported Fluent Bit directives and deliberate exclusions.
3. Run `gofmt` and `go test ./...`.
