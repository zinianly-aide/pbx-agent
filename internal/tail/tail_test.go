package tail

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zinianly-aide/pbx-agent/internal/checkpoint"
)

func TestSplitRecords(t *testing.T) {
	got := SplitRecords("a~~~\n b ~~~")
	if len(got) != 2 {
		t.Fatalf("%#v", got)
	}
	if got[0] != "a" || got[1] != "b" {
		t.Fatalf("bad split: %#v", got)
	}
}

func TestSplitRecordsEmpty(t *testing.T) {
	got := SplitRecords("")
	if len(got) != 0 {
		t.Fatalf("expected 0, got %d", len(got))
	}
}

func TestSplitRecordsOnlyDelimiter(t *testing.T) {
	got := SplitRecords("~~~")
	if len(got) != 0 {
		t.Fatalf("expected 0, got %d", len(got))
	}
}

func TestSplitRecordsWhitespace(t *testing.T) {
	got := SplitRecords("  ~~~  ")
	if len(got) != 0 {
		t.Fatalf("expected 0, got %d", len(got))
	}
}

func TestPollReadsLatestFile(t *testing.T) {
	dir := t.TempDir()
	ckptDir := t.TempDir()
	ckpt := checkpoint.New(ckptDir + "/ckpt.json")

	// Create log files
	_ = os.WriteFile(filepath.Join(dir, "log1.log"), []byte("record1"), 0644)
	_ = os.WriteFile(filepath.Join(dir, "log2.log"), []byte("record2"), 0644)

	tailer := &Tailer{
		Pattern:      filepath.Join(dir, "*.log"),
		Store:        ckpt,
		PollInterval: 100 * time.Millisecond,
	}

	var handled bool
	handler := func(filename string, offset int64, data string) error {
		if !strings.HasSuffix(filename, "log2.log") {
			t.Fatalf("expected latest file log2.log, got %s", filename)
		}
		if data != "record2" {
			t.Fatalf("expected 'record2', got %q", data)
		}
		handled = true
		return nil
	}

	var st checkpoint.State
	if err := tailer.poll(handler, &st); err != nil {
		t.Fatal(err)
	}
	if !handled {
		t.Fatal("handler not called")
	}
	if st.Filename == "" || st.Offset == 0 {
		t.Fatalf("state not updated: %#v", st)
	}
}

func TestPollNoFiles(t *testing.T) {
	dir := t.TempDir()
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	tailer := &Tailer{
		Pattern: filepath.Join(dir, "*.log"),
		Store:   ckpt,
	}
	var st checkpoint.State
	if err := tailer.poll(func(string, int64, string) error { t.Fatal("should not be called"); return nil }, &st); err != nil {
		t.Fatal(err)
	}
}

func TestPollIncrementalRead(t *testing.T) {
	dir := t.TempDir()
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	path := filepath.Join(dir, "data.log")

	// Write initial data
	_ = os.WriteFile(path, []byte("first-chunk"), 0644)

	tailer := &Tailer{
		Pattern: filepath.Join(dir, "*.log"),
		Store:   ckpt,
	}

	// First poll — should read everything
	var data1 string
	st := checkpoint.State{}
	if err := tailer.poll(func(fn string, off int64, data string) error {
		data1 = data
		return nil
	}, &st); err != nil {
		t.Fatal(err)
	}
	if data1 != "first-chunk" {
		t.Fatalf("expected 'first-chunk', got %q", data1)
	}
	_ = ckpt.Save(st)

	// Append more data
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	_, _ = f.WriteString("-second-chunk")
	_ = f.Close()

	// Second poll — should only read new data
	var data2 string
	st2, _ := ckpt.Load()
	if err := tailer.poll(func(fn string, off int64, data string) error {
		data2 = data
		return nil
	}, &st2); err != nil {
		t.Fatal(err)
	}
	if data2 != "-second-chunk" {
		t.Fatalf("expected '-second-chunk', got %q", data2)
	}
}

func TestPollFileRotated(t *testing.T) {
	dir := t.TempDir()
	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")

	// Initial file
	path := filepath.Join(dir, "current.log")
	_ = os.WriteFile(path, []byte("old-data"), 0644)

	tailer := &Tailer{
		Pattern: filepath.Join(dir, "*.log"),
		Store:   ckpt,
	}

	// Read old file, save checkpoint pointing to it
	st := checkpoint.State{Filename: path, Offset: 8}
	_ = ckpt.Save(st)

	// "Rotate" — new content in same dir, older file removed conceptually
	// The tailer sorts alphabetically, so create a new file that sorts later
	newPath := filepath.Join(dir, "z_new.log")
	_ = os.WriteFile(newPath, []byte("new-data"), 0644)

	var data string
	if err := tailer.poll(func(fn string, off int64, d string) error {
		data = d
		return nil
	}, &st); err != nil {
		t.Fatal(err)
	}
	if data != "new-data" {
		t.Fatalf("expected 'new-data', got %q", data)
	}
}

func TestRunContextCancel(t *testing.T) {
	dir := t.TempDir()
	// Create at least one matching file so poll doesn't return nil immediately
	_ = os.WriteFile(filepath.Join(dir, "test.log"), []byte("test"), 0644)

	ckpt := checkpoint.New(t.TempDir() + "/ckpt.json")
	tailer := &Tailer{
		Pattern:      filepath.Join(dir, "*.log"),
		Store:        ckpt,
		PollInterval: 50 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- tailer.Run(ctx, func(string, int64, string) error { return nil })
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("expected Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestDefaultPollInterval(t *testing.T) {
	tailer := &Tailer{}
	if tailer.PollInterval != 0 {
		t.Fatalf("expected 0")
	}
	// pollInterval gets set inside Run, but we can test it indirectly
	_ = tailer
}

func TestPollDefersIncompleteDelimitedRecord(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.log")
	if err := os.WriteFile(path, []byte("first"), 0644); err != nil {
		t.Fatal(err)
	}
	ckpt := checkpoint.New(filepath.Join(t.TempDir(), "checkpoint.json"))
	tailer := &Tailer{Pattern: filepath.Join(dir, "*.log"), Store: ckpt, RecordSeparator: "~~~"}
	st := checkpoint.State{}
	called := false
	if err := tailer.poll(func(string, int64, string) error { called = true; return nil }, &st); err != nil {
		t.Fatal(err)
	}
	if called || st.Offset != 0 {
		t.Fatalf("incomplete record was committed: called=%v state=%+v", called, st)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("-record~~~next"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := tailer.poll(func(_ string, offset int64, data string) error {
		got = data
		if offset != int64(len("first-record~~~")) {
			t.Fatalf("offset = %d", offset)
		}
		return nil
	}, &st); err != nil {
		t.Fatal(err)
	}
	if got != "first-record~~~" {
		t.Fatalf("got %q", got)
	}
	if st.Offset != int64(len("first-record~~~")) {
		t.Fatalf("checkpoint = %+v", st)
	}
}

func TestCompleteRecordsWithoutSeparatorRetainsLegacyBehavior(t *testing.T) {
	got, committed := completeRecords("partial", "")
	if got != "partial" || committed != len("partial") {
		t.Fatalf("got %q, %d", got, committed)
	}
}

func TestPollDefersUnterminatedLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cdr.log")
	if err := os.WriteFile(path, []byte("first\nsecond"), 0644); err != nil {
		t.Fatal(err)
	}
	ckpt := checkpoint.New(filepath.Join(t.TempDir(), "checkpoint.json"))
	tailer := &Tailer{Pattern: filepath.Join(dir, "*.log"), Store: ckpt, RecordSeparator: "\n"}
	st := checkpoint.State{}
	var first string
	if err := tailer.poll(func(_ string, offset int64, data string) error {
		first = data
		if offset != int64(len("first\n")) {
			t.Fatalf("offset = %d", offset)
		}
		return nil
	}, &st); err != nil {
		t.Fatal(err)
	}
	if first != "first\n" || st.Offset != int64(len("first\n")) {
		t.Fatalf("first poll data=%q state=%+v", first, st)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	var second string
	if err := tailer.poll(func(_ string, _ int64, data string) error { second = data; return nil }, &st); err != nil {
		t.Fatal(err)
	}
	if second != "second\n" {
		t.Fatalf("second poll data=%q", second)
	}
}
