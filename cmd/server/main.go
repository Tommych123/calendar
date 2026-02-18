package main

import (
	"calendar/internal/calendar"
	"calendar/internal/logger"
	"calendar/internal/server"
	"calendar/internal/worker"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	defaultPort := "8080"

	// Флаги
	port := flag.String("port", defaultPort, "Port to run the server on")
	archiveEvery := flag.Duration("archive_every", 5*time.Minute, "How often to archive old events")
	archiveRetentionDays := flag.Int("archive_retention_days", 30, "Archive events older than N days")
	flag.Parse()

	addr := ":" + *port

	// Асинхронный логгер
	lg := logger.New(1024)
	lg.Start()
	defer lg.Close()

	// Создание календаря
	cal := calendar.NewCalendar()

	// Запуск архиватора
	archiver := worker.NewArchiver(cal, *archiveEvery, *archiveRetentionDays, lg)
	archiver.Start()

	// Запуск воркера напоминаний
	reminderWorker := worker.NewReminderWorker(1024, lg)
	reminderWorker.Start()
	defer reminderWorker.Stop()

	// Создание HTTP сервера
	srv := server.NewServer(cal, reminderWorker.Chan())

	// Роутер
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		htmlPath := filepath.Join("internal", "server", "templates", "home.html")
		file, err := os.Open(htmlPath)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprintln(w, "Calendar API running")
			return
		}
		defer file.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.Copy(w, file)
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status": "ok", "service": "calendar", "port": "%s"}`, *port)
	})

	// Маршруты API
	mux.HandleFunc("/create_event", srv.CreateEventHandler)
	mux.HandleFunc("/update_event", srv.UpdateEventHandler)
	mux.HandleFunc("/delete_event", srv.DeleteEventHandler)
	mux.HandleFunc("/events_for_day", srv.EventsForDayHandler)
	mux.HandleFunc("/events_for_week", srv.EventsForWeekHandler)
	mux.HandleFunc("/events_for_month", srv.EventsForMonthHandler)

	// Подключение middleware логирования
	handler := server.LoggingMiddleware(lg, mux)

	lg.Infof("Server starting on http://localhost:%s", *port)

	if err := http.ListenAndServe(addr, handler); err != nil {
		lg.Errorf("Server error: %v", err)
		return
	}
}
