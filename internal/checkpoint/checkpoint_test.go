package checkpoint

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestStoreLoadSave(t *testing.T) {
	path := t.TempDir() + "/checkpoint.json"
	s := New(path)
	st, err := s.Load()
	if err != nil || st.Offset != 0 {
		t.Fatalf("load empty %#v %v", st, err)
	}
	want := State{Filename: "a.log", Offset: 99}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestLoadNonExistent(t *testing.T) {
	// Non-existent file in non-existent dir
	s := New("/tmp/nonexistent-dir/ckpt.json")
	st, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if st.Offset != 0 {
		t.Fatalf("expected zero value")
	}
}

func TestLoadCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "corrupt.json")
	_ = os.WriteFile(path, []byte("{bad json"), 0644)
	s := New(path)
	_, err := s.Load()
	if err == nil {
		t.Fatal("expected error on corrupt file")
	}
}

func TestSaveCreatesDir(t *testing.T) {
	// Save to a path where the directory doesn't exist yet
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "nested", "ckpt.json")
	s := New(path)
	want := State{Filename: "test.log", Offset: 42}
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestPath(t *testing.T) {
	s := New("/tmp/ckpt.json")
	if s.Path() != "/tmp/ckpt.json" {
		t.Fatalf("Path() = %q", s.Path())
	}
}

func TestCurrent(t *testing.T) {
	dir := t.TempDir()
	s := New(dir + "/ckpt.json")
	cur := s.Current()
	if cur.Offset != 0 {
		t.Fatalf("expected empty current, got %#v", cur)
	}
	_ = s.Save(State{Filename: "f.log", Offset: 77})
	cur = s.Current()
	if cur.Filename != "f.log" || cur.Offset != 77 {
		t.Fatalf("current = %#v", cur)
	}
}

func TestConcurrency(t *testing.T) {
	dir := t.TempDir()
	s := New(dir + "/ckpt.json")
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_ = s.Save(State{Filename: "f.log", Offset: int64(n)})
			_, _ = s.Load()
			_ = s.Current()
		}(i)
	}
	wg.Wait()
}
