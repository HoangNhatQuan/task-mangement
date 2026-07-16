package domain

// ErrorCode is a stable, client-facing classification of a failure. The HTTP
// layer maps each code to a status; the frontend switches on it for messaging.
type ErrorCode string

const (
	CodeValidation        ErrorCode = "validation"
	CodeNotFound          ErrorCode = "not_found"
	CodeInvalidTransition ErrorCode = "invalid_transition"
	CodeBadRequest        ErrorCode = "bad_request"
	CodeInternal          ErrorCode = "internal"
)

// Error is a domain-level failure carrying a stable code and, for validation
// failures, a per-field message map. It implements the error interface so it
// can flow through normal Go error returns.
type Error struct {
	Code    ErrorCode
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string { return e.Message }

func ValidationError(fields map[string]string) *Error {
	return &Error{Code: CodeValidation, Message: "Validation failed.", Fields: fields}
}

func BadRequest(message string) *Error {
	return &Error{Code: CodeBadRequest, Message: message}
}

func NotFound() *Error {
	return &Error{Code: CodeNotFound, Message: "Task not found."}
}

func InvalidTransition(message string) *Error {
	return &Error{Code: CodeInvalidTransition, Message: message}
}
