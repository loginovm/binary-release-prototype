package logging

import (
	"io"
	"sync"

	"go.uber.org/zap/zapcore"
)

// BufferedCore is a logger that buffers log entries.
type BufferedCore struct {
	zapcore.LevelEnabler
	enc zapcore.Encoder
	buf *buffer
}

var _ zapcore.Core = (*BufferedCore)(nil)

// NewBufferedCore creates a new buffered logger.
func NewBufferedCore(
	enc zapcore.Encoder,
	enab zapcore.LevelEnabler,
	limit int,
) *BufferedCore {
	return &BufferedCore{
		LevelEnabler: enab,
		enc:          enc,
		buf:          newBuffer(limit),
	}
}

func (c *BufferedCore) Level() zapcore.Level {
	return zapcore.LevelOf(c.LevelEnabler)
}

// With returns a new logger with the given fields.
func (c *BufferedCore) With(fields []zapcore.Field) zapcore.Core {
	clone := &BufferedCore{
		LevelEnabler: c.LevelEnabler,
		enc:          c.enc.Clone(),
		buf:          c.buf,
	}
	for i := range fields {
		fields[i].AddTo(clone.enc)
	}
	return clone
}

func (c *BufferedCore) Check(
	ent zapcore.Entry,
	ce *zapcore.CheckedEntry,
) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

// Write writes the given entry and fields to the buffer.
func (c *BufferedCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	buf, err := c.enc.EncodeEntry(ent, fields)
	if err != nil {
		return err
	}
	defer buf.Free()

	b := make([]byte, buf.Len())
	copy(b, buf.Bytes())
	c.buf.push(b)

	return nil
}

func (c *BufferedCore) Sync() error {
	return nil
}

// Empty reports whether the buffer is empty.
func (c *BufferedCore) Empty() bool {
	return c.buf.empty()
}

// WriteTo writes buffered logs to the specified writer.
func (c *BufferedCore) WriteTo(w io.Writer) (n int64, err error) {
	err = c.buf.do(func(e elem) error {
		m, writeErr := w.Write(e)
		if writeErr != nil {
			return writeErr
		}
		n += int64(m)
		return nil
	})
	return n, err
}

type elem = []byte

type buffer struct {
	mu    sync.Mutex
	data  []elem
	start int
	end   int
	count int
}

func newBuffer(size int) *buffer {
	return &buffer{data: make([]elem, size)}
}

func (b *buffer) empty() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.count == 0
}

func (b *buffer) push(e elem) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.data[b.end] = e

	b.end = (b.end + 1) % len(b.data)

	if b.count == len(b.data) {
		b.start = (b.start + 1) % len(b.data)
	} else {
		b.count++
	}
}

func (b *buffer) do(f func(elem) error) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	defer b.clear()

	for i := 0; i < b.count; i++ {
		if err := f(b.data[(b.start+i)%len(b.data)]); err != nil {
			return err
		}
	}

	return nil
}

func (b *buffer) clear() {
	for i := 0; i < b.count; i++ {
		b.data[(b.start+i)%len(b.data)] = nil
	}

	b.start = 0
	b.end = 0
	b.count = 0
}
