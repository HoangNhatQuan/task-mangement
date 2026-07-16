package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"taskapp/internal/domain"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    domain.ErrorCode  `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		if err := json.NewEncoder(w).Encode(v); err != nil {
			slog.Error("encode response", "err", err)
		}
	}
}

// writeError maps a domain.Error to its HTTP status and typed body. Non-domain
// errors are treated as internal failures and logged with detail, while the
// client only ever sees a generic message (no leaking of internals).
func writeError(w http.ResponseWriter, err error) {
	var de *domain.Error
	if errors.As(err, &de) {
		writeJSON(w, statusForCode(de.Code), errorBody{Error: errorDetail{
			Code:    de.Code,
			Message: de.Message,
			Fields:  de.Fields,
		}})
		return
	}
	slog.Error("unhandled error", "err", err)
	writeJSON(w, http.StatusInternalServerError, errorBody{Error: errorDetail{
		Code:    domain.CodeInternal,
		Message: "Something went wrong.",
	}})
}

func statusForCode(c domain.ErrorCode) int {
	switch c {
	case domain.CodeValidation:
		return http.StatusUnprocessableEntity
	case domain.CodeBadRequest:
		return http.StatusBadRequest
	case domain.CodeNotFound:
		return http.StatusNotFound
	case domain.CodeInvalidTransition:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
