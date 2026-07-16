package domain

import (
	"strings"
	"unicode/utf8"
)

const (
	TitleMaxLen       = 200
	DescriptionMaxLen = 2000
)

// ValidateCreate normalizes and validates create input in place. Title is
// required; priority defaults to medium when omitted.
func ValidateCreate(in *CreateTaskInput) *Error {
	fields := map[string]string{}

	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		fields["title"] = "Title is required."
	} else if utf8.RuneCountInString(in.Title) > TitleMaxLen {
		fields["title"] = "Title must be at most 200 characters."
	}

	in.Description = strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(in.Description) > DescriptionMaxLen {
		fields["description"] = "Description must be at most 2000 characters."
	}

	if in.Priority == "" {
		in.Priority = PriorityMedium
	} else if !in.Priority.Valid() {
		fields["priority"] = "Choose a valid priority."
	}

	if len(fields) > 0 {
		return ValidationError(fields)
	}
	return nil
}

// ValidateUpdate normalizes and validates a partial update in place. At least
// one field must be present, and any present field must be valid.
func ValidateUpdate(in *UpdateTaskInput) *Error {
	if in.Title == nil && in.Description == nil && in.Priority == nil {
		return &Error{
			Code:    CodeValidation,
			Message: "Provide at least one field to update.",
			Fields:  map[string]string{},
		}
	}

	fields := map[string]string{}

	if in.Title != nil {
		t := strings.TrimSpace(*in.Title)
		if t == "" {
			fields["title"] = "Title is required."
		} else if utf8.RuneCountInString(t) > TitleMaxLen {
			fields["title"] = "Title must be at most 200 characters."
		}
		*in.Title = t
	}

	if in.Description != nil {
		d := strings.TrimSpace(*in.Description)
		if utf8.RuneCountInString(d) > DescriptionMaxLen {
			fields["description"] = "Description must be at most 2000 characters."
		}
		*in.Description = d
	}

	if in.Priority != nil && !in.Priority.Valid() {
		fields["priority"] = "Choose a valid priority."
	}

	if len(fields) > 0 {
		return ValidationError(fields)
	}
	return nil
}
