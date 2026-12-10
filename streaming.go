package rsvp

import (
	"io"
	"net/http"
	"sync"
	"time"
)

// WithEagerFlushOn sets r.FlushOnThresholdByteCount = 1
//
// It means flush immediately on every write.
//
// See [Body.FlushOnThresholdByteCount] for more info
func (r Body) WithEagerFlushing() Body {
	r.FlushOnByteCount = 1
	return r
}

// WithFlushOnByteCount sets r.FlushOnByteCount = byteCount
//
// See [Body.FlushOnThresholdByteCount] for more info
func (r Body) WithFlushOnByteCount(byteCount int) Body {
	r.FlushOnByteCount = byteCount
	return r
}

// WithFlushOnInterval sets r.WithFlushOnInterval = interval
//
// See [Body.FlushOnInterval] for more info
func (r Body) WithFlushOnInterval(interval time.Duration) Body {
	r.FlushOnInterval = interval
	return r
}

// WithFlushOnWriteCount sets r.FlushOnWriteCount = count
//
// See [Body.FlushOnWriteCount] for more info
func (r Body) WithFlushOnWriteCount(writeCount int) Body {
	r.FlushOnWriteCount = writeCount
	return r
}

func (r Body) isStreaming() bool {
	return r.FlushOnByteCount > 0 || r.FlushOnInterval > 0 || r.FlushOnWriteCount > 0
}

type flushWriter struct {
	mu              sync.Mutex
	w               io.Writer
	f               http.Flusher
	threshold       int
	writeCountLimit int
	interval        time.Duration
	buffered        int
	writes          int
	timer           *time.Timer
	closed          bool
}

func (fw *flushWriter) Write(p []byte) (int, error) {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	n, err := fw.w.Write(p)
	fw.buffered += n
	if n > 0 {
		fw.writes++
	}
	if err != nil {
		return n, err
	}
	switch {
	case fw.threshold > 0 && fw.buffered >= fw.threshold:
		fw.flushLocked()
	case fw.writeCountLimit > 0 && fw.writes >= fw.writeCountLimit:
		fw.flushLocked()
	case fw.buffered > 0:
		fw.armLocked()
	}
	return n, err
}

func (fw *flushWriter) armLocked() {
	if fw.interval <= 0 || fw.closed || fw.timer != nil {
		return
	}
	fw.timer = time.AfterFunc(fw.interval, func() {
		fw.mu.Lock()
		defer fw.mu.Unlock()
		fw.timer = nil
		if fw.buffered > 0 && !fw.closed {
			fw.flushLocked()
		}
	})
}

func (fw *flushWriter) flushLocked() {
	fw.f.Flush()
	fw.buffered = 0
	fw.writes = 0
	if fw.timer != nil {
		fw.timer.Stop()
		fw.timer = nil
	}
}

func (fw *flushWriter) close() {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	fw.closed = true
	if fw.timer != nil {
		fw.timer.Stop()
		fw.timer = nil
	}
}
