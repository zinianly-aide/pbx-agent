# Real CDR Fluent Bit Compatibility Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Parse each physical record from the captured production CDR log and prove the supported Fluent Bit regex-parser contract with tests.

**Architecture:** Treat newline as the default tail boundary, retaining an unterminated final line until more bytes arrive. The PBX parser regex separately recognizes an optional `~~~` marker and an optional `IC`/`OG` type, then maps the user's capture names into the standard PBX event schema.

**Tech Stack:** Go 1.24, Go RE2, Fluent Bit classic parser configuration.

---

### Task 1: Add regression cases for the captured CDR

**Files:**
- Modify: `internal/parser/parser_test.go`
- Modify: `internal/tail/tail_test.go`

1. Assert all five physical lines in `sample-logs/cdr.log` parse with the configured parser.
2. Assert an unterminated last line is not checkpointed by the tailer.

### Task 2: Correct parser and tail configuration

**Files:**
- Modify: `configs/parsers.conf`
- Modify: `internal/config/config.go`
- Modify: `configs/config.yaml`

1. Capture separator and call type independently so `~~~IC*`, `~~~<id>*`, and `OG*` all parse.
2. Make newline the default record separator.

### Task 3: Establish Fluent Bit compatibility coverage

**Files:**
- Modify: `internal/parser/parser_test.go`
- Modify: `docs/fluentbit-compatibility.md`

1. Cover classic `[PARSER]` loading, Ruby named captures, `Time_*`, `Types`, and `Skip_Empty_Values`.
2. Document unsupported Fluent Bit formats and Onigmo-only regex features.
3. Run package tests, the full test suite, and a build.
