package domain

import (
	"errors"
	"testing"
)

func TestNormalizeStatus(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"", StatusTodo, true},
		{"todo", StatusTodo, true},
		{"  TODO  ", StatusTodo, true},
		{"in progress", StatusInProgress, true},
		{"IN_PROGRESS", StatusInProgress, true},
		{"completed", StatusCompleted, true},
		{"Done", StatusCompleted, true},
		{"archived", StatusArchived, true},
		{"banana", "", false},
		{"inprogress", "", false},
	}

	for _, c := range cases {
		got, err := NormalizeStatus(c.in)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("NormalizeStatus(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
		if !c.ok && err == nil {
			t.Errorf("NormalizeStatus(%q) expected error, got %q", c.in, got)
		}
	}
}

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{StatusTodo, StatusTodo, true},
		{StatusTodo, StatusInProgress, true},
		{StatusTodo, StatusCompleted, true},
		{StatusInProgress, StatusTodo, true},      // restart
		{StatusInProgress, StatusCompleted, true}, // finish
		{StatusCompleted, StatusTodo, false},      // done is done
		{StatusCompleted, StatusArchived, true},
		{StatusArchived, StatusTodo, false}, // terminal
		{StatusArchived, StatusArchived, true},
		{"unknown", StatusTodo, false},
	}

	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.want {
			t.Errorf("CanTransition(%q, %q) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestTransitionErrorWrapsSentinel(t *testing.T) {
	err := TransitionError(StatusCompleted, StatusTodo)
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatal("TransitionError must wrap ErrInvalidTransition for errors.Is")
	}
}
