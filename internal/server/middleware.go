package server

import (
	"calendar/internal/logger"
	"net/http"
	"time"
)

// statusRecorder — обёртка для сохранения статус-кода ответа
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader — перехватывает и сохраняет статус ответа
func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware — логирование запросов и ответов с временем обработки
func LoggingMiddleware(lg *logger.AsyncLogger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}

		if lg != nil {
			lg.Infof("[REQ] %s %s", r.Method, r.URL.Path)
		}

		next.ServeHTTP(rec, r)

		if lg != nil {
			lg.Infof("[RES] %d %s %s (%v)", rec.status, r.Method, r.URL.Path, time.Since(start))
		}
	})
}
