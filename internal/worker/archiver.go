package worker

import (
	"calendar/internal/calendar"
	"calendar/internal/logger"
	"time"
)

type Archiver struct {
	cal           *calendar.Calendar
	interval      time.Duration
	retentionDays int
	lg            *logger.AsyncLogger
}

func NewArchiver(cal *calendar.Calendar, interval time.Duration, retentionDays int, lg *logger.AsyncLogger) *Archiver {
	if interval <= 0 {
		interval = 5 * time.Minute
	}

	if retentionDays <= 0 {
		retentionDays = 30
	}
	return &Archiver{
		cal:           cal,
		interval:      interval,
		retentionDays: retentionDays,
		lg:            lg,
	}

}

func (a *Archiver) Start() {
	ticker := time.NewTicker(a.interval)

	go func() {
		defer ticker.Stop()

		if a.lg != nil {
			a.lg.Infof("[ARCHIVER] started: interval=%v retentionDays=%d", a.interval, a.retentionDays)
		}

		for range ticker.C {
			cutoff := time.Now().AddDate(0, 0, -a.retentionDays).Format("2006-01-02")

			before := 0

			if a.cal != nil {
				before = a.cal.ArchivedCount()
			}

			err := a.cal.ArchiveOldEvents(cutoff)
			after := a.cal.ArchivedCount()

			if a.lg != nil {
				if err != nil {
					a.lg.Errorf("[ARCHIVER] error: %v", err)
				} else {
					moved := after - before
					a.lg.Infof("[ARCHIVER] cutoff=%s moved=%d archived_total=%d", cutoff, moved, after)
				}
			}
		}
	}()
}
