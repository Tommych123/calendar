package worker

import (
	"sync"
	"time"

	"calendar/internal/logger"
	"calendar/internal/models"
)

type ReminderOp int

const (
	OpSchedule ReminderOp = iota
	OpCancel
	OpStop
)

type ReminderCommand struct {
	Op    ReminderOp
	Event models.Event
	ID    int
}

type reminderTask struct {
	EventID  int
	UserID   int
	Title    string
	RemindAt time.Time
}

type ReminderWorker struct {
	ch chan ReminderCommand
	lg *logger.AsyncLogger

	wg       sync.WaitGroup
	stopOnce sync.Once
}

func NewReminderWorker(buffer int, lg *logger.AsyncLogger) *ReminderWorker {
	if buffer <= 0 {
		buffer = 256
	}
	return &ReminderWorker{
		ch: make(chan ReminderCommand, buffer),
		lg: lg,
	}
}

func (w *ReminderWorker) Chan() chan<- ReminderCommand {
	return w.ch
}

func (w *ReminderWorker) Start() {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		w.run()
	}()
}

func (w *ReminderWorker) Stop() {
	w.stopOnce.Do(func() {
		w.ch <- ReminderCommand{Op: OpStop}
		w.wg.Wait()
	})
}

func (w *ReminderWorker) run() {
	tasks := make(map[int]reminderTask)

	var timer *time.Timer
	var timerC <-chan time.Time

	resetTimer := func() {
		if timer != nil {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer = nil
			timerC = nil
		}

		var (
			found   bool
			nearest time.Time
		)
		for _, t := range tasks {
			if !found || t.RemindAt.Before(nearest) {
				nearest = t.RemindAt
				found = true
			}
		}
		if !found {
			return
		}

		d := time.Until(nearest)
		if d < 0 {
			d = 0
		}
		timer = time.NewTimer(d)
		timerC = timer.C
	}

	if w.lg != nil {
		w.lg.Infof("[REMINDER] worker started")
	}

	for {
		select {
		case cmd := <-w.ch:
			switch cmd.Op {
			case OpSchedule:
				if !cmd.Event.HasReminder || cmd.Event.RemindAt == "" {
					delete(tasks, cmd.Event.ID)
					resetTimer()
					continue
				}

				rt, err := time.Parse(time.RFC3339Nano, cmd.Event.RemindAt)
				if err != nil {
					if w.lg != nil {
						w.lg.Errorf("[REMINDER] invalid remind_at for event=%d: %v", cmd.Event.ID, err)
					}
					continue
				}

				tasks[cmd.Event.ID] = reminderTask{
					EventID:  cmd.Event.ID,
					UserID:   cmd.Event.UserID,
					Title:    cmd.Event.Title,
					RemindAt: rt,
				}

				if w.lg != nil {
					w.lg.Infof("[REMINDER] scheduled event=%d user=%d remind_at=%s",
						cmd.Event.ID, cmd.Event.UserID, rt.Format(time.RFC3339Nano))
				}

				resetTimer()

			case OpCancel:
				if _, ok := tasks[cmd.ID]; ok {
					delete(tasks, cmd.ID)
					if w.lg != nil {
						w.lg.Infof("[REMINDER] canceled event=%d", cmd.ID)
					}
					resetTimer()
				}

			case OpStop:
				if w.lg != nil {
					w.lg.Infof("[REMINDER] worker stopped")
				}
				return
			}

		case <-timerC:
			now := time.Now()
			for id, t := range tasks {
				if !t.RemindAt.After(now) {
					if w.lg != nil {
						w.lg.Infof("[REMINDER] FIRE user=%d event=%d title=%q remind_at=%s",
							t.UserID, id, t.Title, t.RemindAt.Format(time.RFC3339Nano))
					}
					delete(tasks, id)
				}
			}
			resetTimer()
		}
	}
}
