package worker_test

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"calendar/internal/logger"
	"calendar/internal/models"
	"calendar/internal/worker"
)

func TestReminderFires(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	lg := logger.New(4096)
	lg.Start()

	rw := worker.NewReminderWorker(1024, lg)
	rw.Start()

	remAt := time.Now().Add(50 * time.Millisecond).Format(time.RFC3339Nano)
	ev := models.Event{
		ID:          1,
		UserID:      10,
		Title:       "Ping",
		Date:        "2024-12-31",
		HasReminder: true,
		RemindAt:    remAt,
	}
	rw.Chan() <- worker.ReminderCommand{Op: worker.OpSchedule, Event: ev}

	time.Sleep(150 * time.Millisecond)

	rw.Stop()
	lg.Close()

	_ = w.Close()
	outBytes, _ := io.ReadAll(r)
	out := string(outBytes)

	if !strings.Contains(out, "[REMINDER] FIRE") {
		t.Fatalf("expected FIRE log, got:\n%s", out)
	}
	if !strings.Contains(out, "Ping") {
		t.Fatalf("expected title in log, got:\n%s", out)
	}
}

func TestReminderCancel(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	lg := logger.New(4096)
	lg.Start()

	rw := worker.NewReminderWorker(1024, lg)
	rw.Start()

	remAt := time.Now().Add(200 * time.Millisecond).Format(time.RFC3339Nano)
	ev := models.Event{
		ID:          2,
		UserID:      10,
		Title:       "WillNotFire",
		Date:        "2024-12-31",
		HasReminder: true,
		RemindAt:    remAt,
	}
	rw.Chan() <- worker.ReminderCommand{Op: worker.OpSchedule, Event: ev}
	rw.Chan() <- worker.ReminderCommand{Op: worker.OpCancel, ID: 2}

	time.Sleep(300 * time.Millisecond)

	rw.Stop()
	lg.Close()

	_ = w.Close()
	outBytes, _ := io.ReadAll(r)
	out := string(outBytes)

	if strings.Contains(out, "WillNotFire") && strings.Contains(out, "[REMINDER] FIRE") {
		t.Fatalf("expected no FIRE for canceled event, got:\n%s", out)
	}
}
