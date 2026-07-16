package domain

// Status is the lifecycle state of a task. The only valid flow is
// Todo -> In Progress -> Done, single-step and forward-only. A task that
// has advanced can never move back to an earlier state.
type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// Priority is the relative importance of a task.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

var statusLabels = map[Status]string{
	StatusTodo:       "Todo",
	StatusInProgress: "In Progress",
	StatusDone:       "Done",
}

// forwardFlow is the single source of truth for allowed transitions.
// Each state maps to the states reachable from it in one step.
var forwardFlow = map[Status][]Status{
	StatusTodo:       {StatusInProgress},
	StatusInProgress: {StatusDone},
	StatusDone:       {},
}

func (s Status) Valid() bool {
	switch s {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	}
	return false
}

func (s Status) Label() string {
	if l, ok := statusLabels[s]; ok {
		return l
	}
	return string(s)
}

func (p Priority) Valid() bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return true
	}
	return false
}

// AllowedNext returns the states reachable from the current one in a single
// step. Terminal states return an empty slice.
func AllowedNext(current Status) []Status {
	next := forwardFlow[current]
	out := make([]Status, len(next))
	copy(out, next)
	return out
}

// CanTransition reports whether moving from -> to is a legal single-step
// forward transition.
func CanTransition(from, to Status) bool {
	for _, n := range forwardFlow[from] {
		if n == to {
			return true
		}
	}
	return false
}
