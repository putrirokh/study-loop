// Package worker runs StudyLoop's background jobs. Today: deadline
// reminder emails — a ticker scans tasks due within the window and
// mails users who haven't been reminded yet (see ADR-0009).
package worker

import (
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
	"time"

	"github.com/putrirokh/study-loop/internal/domain"
	"github.com/putrirokh/study-loop/model"
)

// TaskStore is the slice of db.Storage the worker needs. Narrow by
// design — the real drivers satisfy it implicitly, and tests use a
// tiny fake.
type TaskStore interface {
	GetUsers() ([]model.User, error)
	GetTasks(userID int) ([]model.Task, error)
	UpdateTask(id int, task model.Task) error
}

// EmailSender delivers one email.
type EmailSender interface {
	Send(to, subject, body string) error
}

// SMTPSender sends plain, unauthenticated mail — MailHog-compatible.
type SMTPSender struct {
	Addr string // host:port
	From string
}

func (s SMTPSender) Send(to, subject, body string) error {
	msg := strings.Join([]string{
		"From: " + s.From,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		body,
	}, "\r\n")
	return smtp.SendMail(s.Addr, nil, s.From, []string{to}, []byte(msg))
}

// Worker reminds users about tasks due within the window.
type Worker struct {
	store    TaskStore
	sender   EmailSender
	interval time.Duration // between checks
	window   time.Duration // how far ahead to remind
	now      func() time.Time
}

func New(store TaskStore, sender EmailSender, interval time.Duration, window time.Duration) *Worker {
	return &Worker{
		store:    store,
		sender:   sender,
		interval: interval,
		window:   window,
		now:      time.Now,
	}
}

// Run ticks until ctx is cancelled; the returned channel closes when
// the last tick has finished.
func (w *Worker) Run(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := w.Tick(ctx); err != nil {
					slog.Error("reminder tick failed", "error", err)
				}
			}
		}
	}()
	return done
}

// DueIn returns how long until the task's deadline (treated as the end
// of that day) and whether the deadline string was parseable.
func DueIn(task model.Task, now time.Time) (time.Duration, bool) {
	deadline, err := time.Parse("2006-01-02", task.Deadline)
	if err != nil {
		return 0, false
	}
	due := deadline.Add(24*time.Hour - time.Second)
	return due.Sub(now), true
}

// Tick performs one reminder pass over every user. Per-task failures
// are logged and skipped; they retry on the next tick.
func (w *Worker) Tick(ctx context.Context) error {
	users, err := w.store.GetUsers()
	if err != nil {
		return err
	}

	now := w.now()
	for _, u := range users {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		tasks, err := w.store.GetTasks(u.ID)
		if err != nil {
			slog.Error("reminder: fetch tasks", "user", u.ID, "error", err)
			continue
		}

		for _, t := range tasks {
			if t.RemindedAt != nil || t.Status == domain.StatusCompleted || t.Status == domain.StatusArchived {
				continue // already reminded, done, or retired
			}

			until, ok := DueIn(t, now)
			if !ok || until <= 0 || until > w.window {
				continue // unparseable, overdue, or too far out
			}

			subject := fmt.Sprintf("StudyLoop: %q is due %s", t.Title, t.Deadline)
			body := fmt.Sprintf(
				"Hi %s,\n\nYour task %q is due on %s (about %.0f hours from now).\n\n— StudyLoop",
				u.Fullname, t.Title, t.Deadline, until.Hours(),
			)
			if err := w.sender.Send(u.Email, subject, body); err != nil {
				slog.Error("reminder: send failed", "task", t.ID, "error", err)
				continue // retried next tick
			}

			stamped := w.now()
			t.RemindedAt = &stamped
			if err := w.store.UpdateTask(t.ID, t); err != nil {
				slog.Error("reminder: stamp failed", "task", t.ID, "error", err)
			}
		}
	}
	return nil
}
