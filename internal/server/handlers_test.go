package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"calendar/internal/calendar"
	"calendar/internal/models"
	"calendar/internal/server"
)

func newMux() *http.ServeMux {
	cal := calendar.NewCalendar()
	srv := server.NewServer(cal, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("/create_event", srv.CreateEventHandler)
	mux.HandleFunc("/update_event", srv.UpdateEventHandler)
	mux.HandleFunc("/delete_event", srv.DeleteEventHandler)
	mux.HandleFunc("/events_for_day", srv.EventsForDayHandler)
	mux.HandleFunc("/events_for_week", srv.EventsForWeekHandler)
	mux.HandleFunc("/events_for_month", srv.EventsForMonthHandler)
	return mux
}

func extractID(s string) int {
	re := regexp.MustCompile(`\d+`)
	m := re.FindString(s)
	if m == "" {
		return 0
	}
	var id int
	for _, ch := range m {
		id = id*10 + int(ch-'0')
	}
	return id
}

func TestCreateUpdateDeleteFlow(t *testing.T) {
	mux := newMux()

	createBody := `{"user_id":1,"date":"2024-12-31","title":"Event 1"}`
	req := httptest.NewRequest(http.MethodPost, "/create_event", bytes.NewBufferString(createBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}

	var sr models.SuccessResponse
	_ = json.Unmarshal(w.Body.Bytes(), &sr)
	id := extractID(sr.Result)
	if id == 0 {
		t.Fatalf("failed to parse id from: %q", sr.Result)
	}

	// GET
	req = httptest.NewRequest(http.MethodGet, "/events_for_day?user_id=1&date=2024-12-31", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("get day status=%d body=%s", w.Code, w.Body.String())
	}
	var er models.EventsResponse
	_ = json.Unmarshal(w.Body.Bytes(), &er)
	if len(er.Result) != 1 || er.Result[0].Title != "Event 1" {
		t.Fatalf("unexpected events: %#v", er.Result)
	}

	// UPDATE
	updateBody := `{"id":` + regexp.MustCompile(`\d+`).FindString(sr.Result) + `,"title":"Event 1 Updated"}`
	req = httptest.NewRequest(http.MethodPost, "/update_event", bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("update status=%d body=%s", w.Code, w.Body.String())
	}

	// GET 
	req = httptest.NewRequest(http.MethodGet, "/events_for_day?user_id=1&date=2024-12-31", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &er)
	if len(er.Result) != 1 || er.Result[0].Title != "Event 1 Updated" {
		t.Fatalf("unexpected events after update: %#v", er.Result)
	}

	// DELETE
	delBody := `{"id":` + regexp.MustCompile(`\d+`).FindString(sr.Result) + `}`
	req = httptest.NewRequest(http.MethodPost, "/delete_event", bytes.NewBufferString(delBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("delete status=%d body=%s", w.Code, w.Body.String())
	}

	// GET
	req = httptest.NewRequest(http.MethodGet, "/events_for_day?user_id=1&date=2024-12-31", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &er)
	if len(er.Result) != 0 {
		t.Fatalf("expected empty after delete, got: %#v", er.Result)
	}

	_ = id
}

func TestReminderValidation(t *testing.T) {
	mux := newMux()

	body := `{"user_id":1,"title":"X","date":"2024-12-31","has_reminder":true}`
	req := httptest.NewRequest(http.MethodPost, "/create_event", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Fatalf("expected 400, got=%d body=%s", w.Code, w.Body.String())
	}
}
