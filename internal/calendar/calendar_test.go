package calendar

import (
	"calendar/internal/models"
	"reflect"
	"testing"
)

// TestNewCalendar — проверяет создание нового календаря
func TestNewCalendar(t *testing.T) {
	cal := NewCalendar()
	if cal == nil {
		t.Fatalf("NewCalendar returned nil")
	}
	if len(cal.events) != 0 {
		t.Fatalf("expected empty events map")
	}
}

// TestCreateEvent — проверяет создание событий
func TestCreateEvent(t *testing.T) {
	cal := NewCalendar()

	tests := []struct {
		name    string
		userID  int
		date    string
		title   string
		wantErr error
	}{
		{"valid event", 1, "2024-01-01", "Test event", nil},
		{"invalid user", 0, "2024-01-01", "Title", ErrInvalidUserID},
		{"invalid date", 1, "invalid", "Title", ErrInvalidDate},
		{"empty title", 1, "2024-01-01", "", ErrEmptyTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cal.CreateEvent(tt.userID, tt.date, tt.title)
			if err != tt.wantErr {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}
		})
	}
}

// TestUpdateEvent — проверяет обновление событий по ID
func TestUpdateEvent(t *testing.T) {
	cal := NewCalendar()
	ev, _ := cal.CreateEvent(1, "2024-01-01", "Test event")

	updated, err := cal.UpdateEvent(ev.ID, "Updated", "2024-02-02")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if updated.Title != "Updated" || updated.Date != "2024-02-02" {
		t.Fatalf("update failed")
	}
}

// TestDeleteEvent — проверяет удаление событий
func TestDeleteEvent(t *testing.T) {
	cal := NewCalendar()
	ev, _ := cal.CreateEvent(1, "2024-01-01", "Event")

	err := cal.DeleteEvent(ev.ID)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

// TestGetEventsForDay — проверяет получение событий за день
func TestGetEventsForDay(t *testing.T) {
	cal := NewCalendar()
	ev, _ := cal.CreateEvent(1, "2024-01-01", "Day event")

	events, _ := cal.GetEventsForDay(1, "2024-01-01")
	if !reflect.DeepEqual(events, []models.Event{ev}) {
		t.Fatalf("unexpected events: %#v", events)
	}
}

// TestGetEventsForWeek — проверяет получение событий за неделю
func TestGetEventsForWeek(t *testing.T) {
	cal := NewCalendar()
	ev, _ := cal.CreateEvent(1, "2024-01-01", "Week event")

	events, _ := cal.GetEventsForWeek(1, "2024-01-01")
	if len(events) != 1 {
		t.Fatalf("week events not found")
	}
	if events[0] != ev {
		t.Fatalf("unexpected event")
	}
}

// TestGetEventsForMonth — проверяет получение событий за месяц
func TestGetEventsForMonth(t *testing.T) {
	cal := NewCalendar()
	ev, _ := cal.CreateEvent(1, "2024-01-15", "Month event")

	events, _ := cal.GetEventsForMonth(1, "2024-01-01")
	if len(events) != 1 {
		t.Fatalf("month events not found")
	}
	if events[0] != ev {
		t.Fatalf("unexpected event")
	}
}

func TestArchiveOldEvents(t *testing.T) {
	cal := NewCalendar()

	_, _ = cal.CreateEvent(1, "2024-01-01", "old")
	_, _ = cal.CreateEvent(1, "2024-02-01", "newer")

	if err := cal.ArchiveOldEvents("2024-02-01"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if cal.ArchivedCount() != 1 {
		t.Fatalf("expected 1 archived event, got %d", cal.ArchivedCount())
	}

	events, _ := cal.GetEventsForMonth(1, "2024-02-01")
	if len(events) != 1 || events[0].Title != "newer" {
		t.Fatalf("expected only 'newer' active event, got %#v", events)
	}
}
