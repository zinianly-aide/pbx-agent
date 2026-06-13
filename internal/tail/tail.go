package tail

import (
	"context"
	"github.com/zinianly-aide/pbx-agent/internal/checkpoint"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Handler func(filename string, offset int64, data string) error

type Tailer struct {
	Pattern      string
	Store        *checkpoint.Store
	PollInterval time.Duration
}

func (t *Tailer) Run(ctx context.Context, h Handler) error {
	if t.PollInterval == 0 {
		t.PollInterval = time.Second
	}
	st, _ := t.Store.Load()
	tick := time.NewTicker(t.PollInterval)
	defer tick.Stop()
	for {
		if err := t.poll(h, &st); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
func (t *Tailer) poll(h Handler, st *checkpoint.State) error {
	files, err := filepath.Glob(t.Pattern)
	if err != nil {
		return err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil
	}
	file := files[len(files)-1]
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	off := int64(0)
	if st.Filename == file && st.Offset <= info.Size() {
		off = st.Offset
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err = f.Seek(off, io.SeekStart); err != nil {
		return err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	newOff := off + int64(len(b))
	if err := h(file, newOff, string(b)); err != nil {
		return err
	}
	*st = checkpoint.State{Filename: file, Offset: newOff}
	return t.Store.Save(*st)
}
func SplitRecords(buf string) []string {
	parts := strings.Split(buf, "~~~")
	out := []string{}
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return out
}
