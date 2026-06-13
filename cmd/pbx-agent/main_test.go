package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestFatalCode(t *testing.T) {
	var stderr bytes.Buffer
	if code := fatalCode(nil, &stderr); code != 0 {
		t.Fatalf("nil error code = %d", code)
	}
	if code := fatalCode(context.Canceled, &stderr); code != 0 {
		t.Fatalf("context canceled code = %d", code)
	}
	if code := fatalCode(errors.New("boom"), &stderr); code != 1 {
		t.Fatalf("real error code = %d", code)
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Fatalf("stderr missing error: %q", stderr.String())
	}
}

func TestRunBadFlag(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-badflag"}, &stderr); code != 2 {
		t.Fatalf("code = %d stderr=%q", code, stderr.String())
	}
}

func TestRunBadConfig(t *testing.T) {
	var stderr bytes.Buffer
	bad := t.TempDir() + "/bad.yaml"
	if err := os.WriteFile(bad, []byte("agent: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"-config", bad}, &stderr); code != 1 {
		t.Fatalf("code = %d stderr=%q", code, stderr.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-config", "../../configs/config.yaml", "wat"}, &stderr); code != 2 {
		t.Fatalf("code = %d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "unknown command wat") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
