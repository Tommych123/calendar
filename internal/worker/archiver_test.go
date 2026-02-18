package worker_test

import (
	"testing"
	"time"

	"calendar/internal/calendar"
	"calendar/internal/worker"
)

func TestArchiverMovesOldEvents(t *testing.T) {
	cal := calendar.NewCalendar()

	// старый
	_, _ = cal.CreateEvent(1, "2000-01-01", "old")
	// новый
	_, _ = cal.CreateEvent(1, "2099-01-01", "new")

	a := worker.NewArchiver(cal, 20*time.Millisecond, 1, nil)
	a.Start()

	time.Sleep(80 * time.Millisecond)

	if cal.ArchivedCount() != 1 {
		t.Fatalf("expected 1 archived event, got %d", cal.ArchivedCount())
	}
}
