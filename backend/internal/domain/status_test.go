package domain

import "testing"

func TestCanTransition_ForwardOnlySingleStep(t *testing.T) {
	cases := []struct {
		name string
		from Status
		to   Status
		want bool
	}{
		{"todo to in_progress", StatusTodo, StatusInProgress, true},
		{"in_progress to done", StatusInProgress, StatusDone, true},

		{"todo to done skips a step", StatusTodo, StatusDone, false},
		{"in_progress back to todo", StatusInProgress, StatusTodo, false},
		{"done back to in_progress", StatusDone, StatusInProgress, false},
		{"done back to todo", StatusDone, StatusTodo, false},

		{"todo to todo no-op", StatusTodo, StatusTodo, false},
		{"done is terminal", StatusDone, StatusDone, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanTransition(tc.from, tc.to); got != tc.want {
				t.Fatalf("CanTransition(%s, %s) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestAllowedNext(t *testing.T) {
	if got := AllowedNext(StatusTodo); len(got) != 1 || got[0] != StatusInProgress {
		t.Fatalf("AllowedNext(todo) = %v", got)
	}
	if got := AllowedNext(StatusInProgress); len(got) != 1 || got[0] != StatusDone {
		t.Fatalf("AllowedNext(in_progress) = %v", got)
	}
	if got := AllowedNext(StatusDone); len(got) != 0 {
		t.Fatalf("AllowedNext(done) = %v, want empty (terminal)", got)
	}
}

func TestAllowedNext_ReturnsCopy(t *testing.T) {
	got := AllowedNext(StatusTodo)
	got[0] = StatusDone
	if fresh := AllowedNext(StatusTodo); fresh[0] != StatusInProgress {
		t.Fatal("AllowedNext leaked its internal slice; mutation bled through")
	}
}

func TestStatusValid(t *testing.T) {
	for _, s := range []Status{StatusTodo, StatusInProgress, StatusDone} {
		if !s.Valid() {
			t.Fatalf("%s should be valid", s)
		}
	}
	if Status("archived").Valid() {
		t.Fatal("unknown status should be invalid")
	}
}
