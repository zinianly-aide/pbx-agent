package logbuf

import "sync"

type Buffer struct {
	mu    sync.Mutex
	max   int
	items []string
}

func New(max int) *Buffer { return &Buffer{max: max} }
func (b *Buffer) Add(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = append(b.items, s)
	if len(b.items) > b.max {
		b.items = b.items[len(b.items)-b.max:]
	}
}
func (b *Buffer) Items() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.items))
	copy(out, b.items)
	return out
}
