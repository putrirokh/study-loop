package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/putrirokh/study-loop/internal/domain"
	"github.com/putrirokh/study-loop/model"
)

type fakeStore struct {
	users []model.User
	tasks map[int]model.Task
}

func (f *fakeStore) GetUsers() ([]model.User, error) { return f.users, nil }

func (f *fakeStore) GetUserByID(id int) (model.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, errors.New("record not found")
}

func (f *fakeStore) GetTasks(userID int) ([]model.Task, error) {
	var out []model.Task
	for _, t := range f.tasks {
		if t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeStore) UpdateTask(id int, task model.Task) error {
	f.tasks[id] = task
	return nil
}

type recordingSender struct {
	sent  []string
	fail  bool
	calls int
}

func (r *recordingSender) Send(to, subject, body string) error {
	r.calls++
	if r.fail {
		return errors.New("smtp down")
	}
	r.sent = append(r.sent, to+" | "+subject)
	return nil
}

func newTestWorker(now time.Time, store *fakeStore, sender *recordingSender) *Worker {
	w := New(store, sender, time.Minute, 24*time.Hour)
	w.now = func() time.Time { return now }
	return w
}

func TestTickRemindsDueTaskAndStampsIt(t *testing.T) {
	now := time.Date(2027, 1, 11, 6, 0, 0, 0, time.UTC) // 18h before end of Jan 11
	store := &fakeStore{
		users: []model.User{{ID: 1, Fullname: "Ada", Email: "ada@mail.com"}},
		tasks: map[int]model.Task{
			1: {ID: 1, UserID: 1, Title: "Calculus", Deadline: "2027-01-11", Status: domain.StatusInProgress},
		},
	}
	sender := &recordingSender{}
	w := newTestWorker(now, store, sender)

	if err := w.Tick(context.Background()); err != nil {
		t.Fatalf("Tick returned error: %v", err)
	}

	if len(sender.sent) != 1 {
		t.Fatalf("expected 1 email, got %d: %v", len(sender.sent), sender.sent)
	}
	if !strings.Contains(sender.sent[0], "ada@mail.com") || !strings.Contains(sender.sent[0], "Calculus") {
		t.Fatalf("unexpected email: %q", sender.sent[0])
	}
	if store.tasks[1].RemindedAt == nil {
		t.Fatal("task was not stamped with reminded_at")
	}

	// Second tick must not re-send.
	if err := w.Tick(context.Background()); err != nil {
		t.Fatalf("second Tick returned error: %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("duplicate reminder: %d calls", sender.calls)
	}
}

func TestTickSkipsFinishedOverdueAndFarTasks(t *testing.T) {
	now := time.Date(2027, 1, 11, 6, 0, 0, 0, time.UTC)
	sender := &recordingSender{}
	store := &fakeStore{
		users: []model.User{{ID: 1, Fullname: "Ada", Email: "ada@mail.com"}},
		tasks: map[int]model.Task{
			1: {ID: 1, UserID: 1, Title: "Done", Deadline: "2027-01-11", Status: domain.StatusCompleted},
			2: {ID: 2, UserID: 1, Title: "Archived", Deadline: "2027-01-11", Status: domain.StatusArchived},
			3: {ID: 3, UserID: 1, Title: "Overdue", Deadline: "2027-01-09", Status: domain.StatusTodo},
			4: {ID: 4, UserID: 1, Title: "Far out", Deadline: "2027-02-01", Status: domain.StatusTodo},
			5: {ID: 5, UserID: 1, Title: "Bad date", Deadline: "not-a-date", Status: domain.StatusTodo},
		},
	}
	w := newTestWorker(now, store, sender)

	if err := w.Tick(context.Background()); err != nil {
		t.Fatalf("Tick returned error: %v", err)
	}
	if sender.calls != 0 {
		t.Fatalf("expected no emails, got %d", sender.calls)
	}
}

func TestTickRetriesWhenSendFails(t *testing.T) {
	now := time.Date(2027, 1, 11, 6, 0, 0, 0, time.UTC)
	store := &fakeStore{
		users: []model.User{{ID: 1, Fullname: "Ada", Email: "ada@mail.com"}},
		tasks: map[int]model.Task{
			1: {ID: 1, UserID: 1, Title: "Calculus", Deadline: "2027-01-11", Status: domain.StatusInProgress},
		},
	}
	sender := &recordingSender{fail: true}
	w := newTestWorker(now, store, sender)

	if err := w.Tick(context.Background()); err != nil {
		t.Fatalf("Tick returned error: %v", err)
	}
	if store.tasks[1].RemindedAt != nil {
		t.Fatal("task stamped despite failed send; the reminder would be lost")
	}
}
