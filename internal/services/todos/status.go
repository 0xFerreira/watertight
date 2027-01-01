package todos

import "watertight/internal/services/todos/internal/store"

// Status says whether a todo is paid for: it is charged when created, and a refused one can be retried.
type Status int

const (
	StatusProcessing Status = iota + 1
	StatusActive
	StatusRefused
)

func toStatus(s store.TodoStatus) Status {
	switch s {
	case store.TodoProcessing:
		return StatusProcessing
	case store.TodoActive:
		return StatusActive
	case store.TodoRefused:
		return StatusRefused
	}
	panic("unknown todo status " + string(s))
}

func fromStatus(s Status) store.TodoStatus {
	switch s {
	case StatusProcessing:
		return store.TodoProcessing
	case StatusActive:
		return store.TodoActive
	case StatusRefused:
		return store.TodoRefused
	}
	panic("unknown todo status")
}
