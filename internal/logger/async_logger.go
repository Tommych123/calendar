package logger

import (
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type Record struct {
	Time    time.Time
	Level   string
	Message string
}

type AsyncLogger struct {
	ch      chan Record
	out     *log.Logger
	wg      sync.WaitGroup
	closed  atomic.Bool
	dropped atomic.Uint64
}

func New(buffer int) *AsyncLogger {
	if buffer <= 0 {
		buffer = 256
	}
	return &AsyncLogger{ch: make(chan Record, buffer), out: log.New(os.Stdout, "", 0)}
}

func (l *AsyncLogger) Start() {
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		for rec := range l.ch {
			l.out.Printf("%s [%s] %s",
				rec.Time.Format(time.RFC3339Nano),
				rec.Level,
				rec.Message)
		}
	}()
}

func (l *AsyncLogger) Log(level, msg string) {
	if l.closed.Load() {
		return
	}

	rec := Record{
		Time:    time.Now(),
		Level:   level,
		Message: msg,
	}

	select {
	case l.ch <- rec:
	default:
		l.dropped.Add(1)
	}
}

func (l *AsyncLogger) Logf(level, format string, args ...any) {
	l.Log(level, fmt.Sprintf(format, args...))
}

func (l *AsyncLogger) Infof(format string, args ...any)  { l.Logf("INFO", format, args...) }
func (l *AsyncLogger) Warnf(format string, args ...any)  { l.Logf("WARN", format, args...) }
func (l *AsyncLogger) Errorf(format string, args ...any) { l.Logf("ERROR", format, args...) }

func (l *AsyncLogger) Dropped() uint64 {
	return l.dropped.Load()
}

func (l *AsyncLogger) Close() {
	if l.closed.Swap(true) {
		return
	}
	close(l.ch)
	l.wg.Wait()
}
