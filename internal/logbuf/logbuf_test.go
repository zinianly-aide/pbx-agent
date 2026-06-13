package logbuf

import (
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	b := New(10)
	if b == nil {
		t.Fatal("New returned nil")
	}
	if b.max != 10 {
		t.Fatalf("max = %d, want 10", b.max)
	}
}

func TestAddAndItems(t *testing.T) {
	b := New(100)
	items := b.Items()
	if len(items) != 0 {
		t.Fatalf("expected empty, got %d", len(items))
	}
	b.Add("hello")
	b.Add("world")
	items = b.Items()
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0] != "hello" || items[1] != "world" {
		t.Fatalf("got %#v", items)
	}
}

func TestMaxCapacity(t *testing.T) {
	b := New(3)
	b.Add("a")
	b.Add("b")
	b.Add("c")
	b.Add("d") // should evict "a"
	items := b.Items()
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0] != "b" || items[1] != "c" || items[2] != "d" {
		t.Fatalf("got %#v", items)
	}
}

func TestItemsIsolation(t *testing.T) {
	b := New(10)
	b.Add("original")
	items := b.Items()
	items[0] = "mutated"
	if b.Items()[0] != "original" {
		t.Fatal("Items() should return a copy")
	}
}

func TestConcurrency(t *testing.T) {
	b := New(1000)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				b.Add("msg")
			}
		}()
	}
	wg.Wait()
	items := b.Items()
	if len(items) != 1000 {
		t.Fatalf("expected 1000 items, got %d", len(items))
	}
}
