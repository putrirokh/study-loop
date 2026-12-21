// Package domain holds StudyLoop's product rules that are independent
// of HTTP and storage. Everything here is a pure function over plain
// data, which makes it trivially unit-testable (see ADR-0006).
package domain

import (
	"fmt"
	"strings"
)

// Canonical task statuses.
const (
	StatusTodo       = "Todo"
	StatusInProgress = "In Progress"
	StatusCompleted  = "Completed"
	StatusArchived   = "Archived"
)

// ErrInvalidTransition is returned when a task moves between statuses
// against the lifecycle rules. Handlers map it to 409 Conflict.
var ErrInvalidTransition = fmt.Errorf("invalid status transition")

// allowedTransitions maps each status to the statuses it may move to.
// Keeping the same status is always allowed and is not a transition.
//
//	todo -> in progress -> completed -> archived
//	  \----------^            |        (archived is terminal)
//	  (restart)              (only archive once done)
var allowedTransitions = map[string][]string{
	StatusTodo:       {StatusInProgress, StatusCompleted, StatusArchived},
	StatusInProgress: {StatusCompleted, StatusTodo, StatusArchived},
	StatusCompleted:  {StatusArchived},
	StatusArchived:   {},
}

// NormalizeStatus maps free-form client input to a canonical status.
// Empty input defaults to Todo.
func NormalizeStatus(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, "_", " "))) {
	case "", "todo":
		return StatusTodo, nil
	case "in progress":
		return StatusInProgress, nil
	case "completed", "done":
		return StatusCompleted, nil
	case "archived":
		return StatusArchived, nil
	default:
		return "", fmt.Errorf("invalid status %q (use todo, in progress, completed or archived)", s)
	}
}

// CanTransition reports whether a task may move from status from to
// status to. Unknown statuses can never transition away.
func CanTransition(from, to string) bool {
	if from == to {
		return true
	}
	for _, next := range allowedTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// TransitionError builds the error for an illegal move, wrapping
// ErrInvalidTransition so handlers can detect it with errors.Is.
func TransitionError(from, to string) error {
	return fmt.Errorf("%w: %q -> %q", ErrInvalidTransition, from, to)
}
