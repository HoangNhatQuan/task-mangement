package domain

import (
	"strings"
	"testing"
)

func TestValidateCreate(t *testing.T) {
	t.Run("requires title", func(t *testing.T) {
		in := &CreateTaskInput{Title: "   "}
		err := ValidateCreate(in)
		if err == nil || err.Fields["title"] == "" {
			t.Fatalf("expected title error, got %+v", err)
		}
	})

	t.Run("defaults priority to medium", func(t *testing.T) {
		in := &CreateTaskInput{Title: "Write tests"}
		if err := ValidateCreate(in); err != nil {
			t.Fatalf("unexpected error: %+v", err)
		}
		if in.Priority != PriorityMedium {
			t.Fatalf("priority = %s, want medium", in.Priority)
		}
	})

	t.Run("trims title and description", func(t *testing.T) {
		in := &CreateTaskInput{Title: "  hello  ", Description: "  body  "}
		if err := ValidateCreate(in); err != nil {
			t.Fatalf("unexpected error: %+v", err)
		}
		if in.Title != "hello" || in.Description != "body" {
			t.Fatalf("not trimmed: %q / %q", in.Title, in.Description)
		}
	})

	t.Run("rejects unknown priority", func(t *testing.T) {
		in := &CreateTaskInput{Title: "ok", Priority: Priority("urgent")}
		err := ValidateCreate(in)
		if err == nil || err.Fields["priority"] == "" {
			t.Fatalf("expected priority error, got %+v", err)
		}
	})

	t.Run("rejects overlong title", func(t *testing.T) {
		in := &CreateTaskInput{Title: strings.Repeat("a", TitleMaxLen+1)}
		if err := ValidateCreate(in); err == nil || err.Fields["title"] == "" {
			t.Fatalf("expected title length error, got %+v", err)
		}
	})
}

func TestValidateUpdate(t *testing.T) {
	t.Run("requires at least one field", func(t *testing.T) {
		if err := ValidateUpdate(&UpdateTaskInput{}); err == nil {
			t.Fatal("expected error for empty update")
		}
	})

	t.Run("rejects blank title when present", func(t *testing.T) {
		blank := "   "
		if err := ValidateUpdate(&UpdateTaskInput{Title: &blank}); err == nil {
			t.Fatal("expected error for blank title")
		}
	})

	t.Run("accepts partial priority update", func(t *testing.T) {
		p := PriorityHigh
		if err := ValidateUpdate(&UpdateTaskInput{Priority: &p}); err != nil {
			t.Fatalf("unexpected error: %+v", err)
		}
	})
}
