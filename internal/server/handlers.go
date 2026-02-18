package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"calendar/internal/calendar"
	"calendar/internal/models"
	"calendar/internal/worker"
)

// Server — HTTP сервер для работы с календарём
type Server struct {
	calendar   *calendar.Calendar
	reminderCh chan<- worker.ReminderCommand
}

// NewServer — создаёт новый HTTP сервер
func NewServer(cal *calendar.Calendar, reminderCh chan<- worker.ReminderCommand) *Server {
	return &Server{
		calendar:   cal,
		reminderCh: reminderCh,
	}
}

// sendJSON — отправка ответа в JSON формате с заданным статус-кодом
func sendJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// parseQuery — извлекает user_id и date из URL параметров и проверяет корректность
func parseQuery(r *http.Request) (int, string, error) {
	userID, err := strconv.Atoi(r.URL.Query().Get("user_id"))
	if err != nil || userID <= 0 {
		return 0, "", calendar.ErrInvalidUserID
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		return 0, "", calendar.ErrInvalidDate
	}
	return userID, date, nil
}

// parseBody — разбирает тело запроса в структуру
func parseBody(r *http.Request, v interface{}) error {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "application/json") {
		return json.NewDecoder(r.Body).Decode(v)
	}

	if err := r.ParseForm(); err != nil {
		return err
	}

	data := make(map[string]interface{})
	for key, values := range r.Form {
		if len(values) == 0 {
			continue
		}
		raw := values[0]

		if strings.EqualFold(raw, "true") {
			data[key] = true
			continue
		}
		if strings.EqualFold(raw, "false") {
			data[key] = false
			continue
		}

		if num, err := strconv.Atoi(raw); err == nil {
			data[key] = num
			continue
		}

		data[key] = raw
	}

	rawJSON, _ := json.Marshal(data)
	return json.Unmarshal(rawJSON, v)
}

// mapErrorToStatus — сопоставляет ошибки календаря с HTTP статус-кодами
func mapErrorToStatus(err error) int {
	switch err {
	case calendar.ErrInvalidDate,
		calendar.ErrInvalidUserID,
		calendar.ErrEmptyTitle,
		calendar.ErrInvalidStartAt,
		calendar.ErrInvalidRemindAt,
		calendar.ErrRemindAtRequired,
		calendar.ErrStartAtOrDateNeeded:
		return 400

	case calendar.ErrEventNotFound:
		return 503
	}
	return 500
}

func (s *Server) scheduleOrCancelReminder(ev models.Event) {
	if s.reminderCh == nil {
		return
	}
	if ev.HasReminder && ev.RemindAt != "" {
		s.reminderCh <- worker.ReminderCommand{Op: worker.OpSchedule, Event: ev}
	} else {
		s.reminderCh <- worker.ReminderCommand{Op: worker.OpCancel, ID: ev.ID}
	}
}

// CreateEventHandler — обработчик создания события
func (s *Server) CreateEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendJSON(w, models.ErrorResponse{Error: "method not allowed"}, 405)
		return
	}

	var req models.CreateEventRequest
	if err := parseBody(r, &req); err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, 400)
		return
	}

	event, err := s.calendar.CreateEventWithReminder(
		req.UserID,
		req.Date,
		req.Title,
		req.StartAt,
		req.HasReminder,
		req.RemindAt,
	)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	s.scheduleOrCancelReminder(event)

	sendJSON(w, models.SuccessResponse{
		Result: "Event created with ID: " + strconv.Itoa(event.ID),
	}, 200)
}

// UpdateEventHandler — обработчик обновления события по ID
func (s *Server) UpdateEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendJSON(w, models.ErrorResponse{Error: "method not allowed"}, 405)
		return
	}

	var req models.UpdateEventRequest
	if err := parseBody(r, &req); err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, 400)
		return
	}

	event, err := s.calendar.UpdateEventWithReminder(
		req.ID,
		req.Title,
		req.Date,
		req.StartAt,
		req.HasReminder,
		req.RemindAt,
	)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	s.scheduleOrCancelReminder(event)

	sendJSON(w, models.SuccessResponse{
		Result: "Event " + strconv.Itoa(event.ID) + " updated",
	}, 200)
}

// DeleteEventHandler — обработчик удаления события по ID
func (s *Server) DeleteEventHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		sendJSON(w, models.ErrorResponse{Error: "method not allowed"}, 405)
		return
	}

	var req models.DeleteEventRequest
	if err := parseBody(r, &req); err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, 400)
		return
	}

	err := s.calendar.DeleteEvent(req.ID)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	if s.reminderCh != nil {
		s.reminderCh <- worker.ReminderCommand{Op: worker.OpCancel, ID: req.ID}
	}

	sendJSON(w, models.SuccessResponse{
		Result: "Event deleted",
	}, 200)
}

// EventsForDayHandler — получение событий пользователя за указанный день
func (s *Server) EventsForDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendJSON(w, models.ErrorResponse{Error: "method not allowed"}, 405)
		return
	}

	userID, date, err := parseQuery(r)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	events, err := s.calendar.GetEventsForDay(userID, date)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	sendJSON(w, models.EventsResponse{Result: events}, 200)
}

// EventsForWeekHandler — получение событий пользователя за неделю
func (s *Server) EventsForWeekHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendJSON(w, models.ErrorResponse{Error: "method not allowed"}, 405)
		return
	}

	userID, date, err := parseQuery(r)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	events, err := s.calendar.GetEventsForWeek(userID, date)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	sendJSON(w, models.EventsResponse{Result: events}, 200)
}

// EventsForMonthHandler — получение событий пользователя за месяц
func (s *Server) EventsForMonthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		sendJSON(w, models.ErrorResponse{Error: "method not allowed"}, 405)
		return
	}

	userID, date, err := parseQuery(r)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	events, err := s.calendar.GetEventsForMonth(userID, date)
	if err != nil {
		sendJSON(w, models.ErrorResponse{Error: err.Error()}, mapErrorToStatus(err))
		return
	}

	sendJSON(w, models.EventsResponse{Result: events}, 200)
}
