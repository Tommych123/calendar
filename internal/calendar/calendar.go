package calendar

import (
	"errors"
	"sort"
	"sync"
	"time"

	"calendar/internal/models"
)

// Ошибки календаря
var (
	ErrInvalidUserID = errors.New("invalid user_id")
	ErrInvalidDate   = errors.New("invalid date")
	ErrEventNotFound = errors.New("event not found")
	ErrEmptyTitle    = errors.New("event title is empty")

	ErrInvalidStartAt      = errors.New("invalid start_at")
	ErrInvalidRemindAt     = errors.New("invalid remind_at")
	ErrRemindAtRequired    = errors.New("remind_at required when has_reminder=true")
	ErrStartAtOrDateNeeded = errors.New("date or start_at is required")
)

// Calendar — структура для хранения и управления событиями
type Calendar struct {
	mu sync.RWMutex

	events   map[int]models.Event
	archived map[int]models.Event
	nextID   int
}

// NewCalendar — конструктор календаря
func NewCalendar() *Calendar {
	return &Calendar{
		events:   make(map[int]models.Event),
		archived: make(map[int]models.Event),
		nextID:   1,
	}
}

func parseYYYYMMDD(date string) (time.Time, error) {
	return time.Parse("2006-01-02", date)
}

func parseRFC3339Any(s string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, s) // RFC3339Nano принимает и без дробной части, и с дробной
}

// CreateEvent — старый метод
func (c *Calendar) CreateEvent(userID int, date string, title string) (models.Event, error) {
	return c.CreateEventWithReminder(userID, date, title, "", false, "")
}

// CreateEventWithReminder — новый метод(поддерживает start_at / remind_at)
func (c *Calendar) CreateEventWithReminder(
	userID int,
	date string,
	title string,
	startAt string,
	hasReminder bool,
	remindAt string,
) (models.Event, error) {

	if userID <= 0 {
		return models.Event{}, ErrInvalidUserID
	}
	if title == "" {
		return models.Event{}, ErrEmptyTitle
	}

	// Если задан start_at — парсим и вычисляем Date
	if startAt != "" {
		t, err := parseRFC3339Any(startAt)
		if err != nil {
			return models.Event{}, ErrInvalidStartAt
		}
		date = t.Format("2006-01-02")
	}

	if date == "" {
		return models.Event{}, ErrStartAtOrDateNeeded
	}
	if _, err := parseYYYYMMDD(date); err != nil {
		return models.Event{}, ErrInvalidDate
	}

	// Валидация напоминания
	if hasReminder {
		if remindAt == "" {
			return models.Event{}, ErrRemindAtRequired
		}
		if _, err := parseRFC3339Any(remindAt); err != nil {
			return models.Event{}, ErrInvalidRemindAt
		}
	} else {
		remindAt = ""
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	event := models.Event{
		ID:          c.nextID,
		UserID:      userID,
		Date:        date,
		Title:       title,
		StartAt:     startAt,
		HasReminder: hasReminder,
		RemindAt:    remindAt,
	}

	c.events[c.nextID] = event
	c.nextID++
	return event, nil
}

// UpdateEvent — старый метод
func (c *Calendar) UpdateEvent(id int, title string, date string) (models.Event, error) {
	return c.UpdateEventWithReminder(id, title, date, "", nil, nil)
}

// UpdateEventWithReminder — новый метод(обновление времени/напоминания)
func (c *Calendar) UpdateEventWithReminder(
	id int,
	title string,
	date string,
	startAt string,
	hasReminder *bool,
	remindAt *string,
) (models.Event, error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	event, exists := c.events[id]
	if !exists {
		return models.Event{}, ErrEventNotFound
	}

	if title != "" {
		event.Title = title
	}

	// Если обновили start_at — парсим и выставляем Date
	if startAt != "" {
		t, err := parseRFC3339Any(startAt)
		if err != nil {
			return models.Event{}, ErrInvalidStartAt
		}
		event.StartAt = startAt
		event.Date = t.Format("2006-01-02")
	}

	if date != "" {
		if _, err := parseYYYYMMDD(date); err != nil {
			return models.Event{}, ErrInvalidDate
		}
		event.Date = date
	}

	if hasReminder != nil {
		if !*hasReminder {
			event.HasReminder = false
			event.RemindAt = ""
		} else {
			event.HasReminder = true
			if remindAt != nil && *remindAt != "" {
				if _, err := parseRFC3339Any(*remindAt); err != nil {
					return models.Event{}, ErrInvalidRemindAt
				}
				event.RemindAt = *remindAt
			}
			if event.RemindAt == "" {
				return models.Event{}, ErrRemindAtRequired
			}
		}
	}

	if remindAt != nil {
		if *remindAt == "" {
			// явная очистка
			event.RemindAt = ""
			event.HasReminder = false
		} else {
			if _, err := parseRFC3339Any(*remindAt); err != nil {
				return models.Event{}, ErrInvalidRemindAt
			}
			event.RemindAt = *remindAt
			event.HasReminder = true
		}
	}

	c.events[id] = event
	return event, nil
}

// DeleteEvent — удаление события по ID
func (c *Calendar) DeleteEvent(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.events[id]; !exists {
		return ErrEventNotFound
	}
	delete(c.events, id)
	return nil
}

// filterEvents — фильтрация событий по userID и проверка даты условием
func (c *Calendar) filterEvents(userID int, dateFilter func(time.Time) bool) ([]models.Event, error) {
	result := []models.Event{}
	for _, event := range c.events {
		if event.UserID != userID {
			continue
		}
		eventDate, err := parseYYYYMMDD(event.Date)
		if err != nil {
			continue
		}
		if dateFilter(eventDate) {
			result = append(result, event)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

// GetEventsForDay — получение событий за конкретный день
func (c *Calendar) GetEventsForDay(userID int, date string) ([]models.Event, error) {
	day, err := parseYYYYMMDD(date)
	if err != nil {
		return nil, ErrInvalidDate
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.filterEvents(userID, func(t time.Time) bool {
		return t.Equal(day)
	})
}

// GetEventsForWeek — получение событий за неделю
func (c *Calendar) GetEventsForWeek(userID int, date string) ([]models.Event, error) {
	base, err := parseYYYYMMDD(date)
	if err != nil {
		return nil, ErrInvalidDate
	}
	year, week := base.ISOWeek()

	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.filterEvents(userID, func(t time.Time) bool {
		y, w := t.ISOWeek()
		return y == year && w == week
	})
}

// GetEventsForMonth — получение событий за месяц
func (c *Calendar) GetEventsForMonth(userID int, date string) ([]models.Event, error) {
	base, err := parseYYYYMMDD(date)
	if err != nil {
		return nil, ErrInvalidDate
	}
	year, month, _ := base.Date()

	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.filterEvents(userID, func(t time.Time) bool {
		y, m, _ := t.Date()
		return y == year && m == month
	})
}

// ArchiveOldEvents переносит события старше cutoff (строго меньше cutoff) в архив
func (c *Calendar) ArchiveOldEvents(cutoff string) error {
	cut, err := parseYYYYMMDD(cutoff)
	if err != nil {
		return ErrInvalidDate
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	for id, ev := range c.events {
		d, err := parseYYYYMMDD(ev.Date)
		if err != nil {
			continue
		}
		if d.Before(cut) {
			c.archived[id] = ev
			delete(c.events, id)
		}
	}
	return nil
}

// ArchivedCount — количество архивных событий (для тестов/диагностики)
func (c *Calendar) ArchivedCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.archived)
}
