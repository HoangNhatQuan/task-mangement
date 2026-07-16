package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"

	"taskapp/internal/domain"
)

const maxBodyBytes = 1 << 20 // 1 MiB

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type createTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

type updateTaskRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Priority    *string `json:"priority"`
}

type changeStatusRequest struct {
	Status string `json:"status"`
}

type taskEnvelope struct {
	Data domain.Task `json:"data"`
}

type taskListEnvelope struct {
	Data []domain.Task `json:"data"`
}

// decodeJSON reads a size-capped JSON body into dst, rejecting malformed input
// and trailing garbage with a bad_request domain error.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return domain.BadRequest("Request body is required.")
		}
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return domain.BadRequest("Request body is too large.")
		}
		return domain.BadRequest("Request body must be valid JSON.")
	}
	if dec.More() {
		return domain.BadRequest("Request body must contain a single JSON object.")
	}
	return nil
}

// parseFilter validates the list query parameters. Unknown status/priority
// values are rejected rather than silently ignored, so a typo surfaces clearly.
func parseFilter(q url.Values) (domain.TaskFilter, error) {
	var f domain.TaskFilter

	if raw := q.Get("status"); raw != "" {
		s := domain.Status(raw)
		if !s.Valid() {
			return f, domain.ValidationError(map[string]string{"status": "Unknown status filter."})
		}
		f.Status = &s
	}
	if raw := q.Get("priority"); raw != "" {
		p := domain.Priority(raw)
		if !p.Valid() {
			return f, domain.ValidationError(map[string]string{"priority": "Unknown priority filter."})
		}
		f.Priority = &p
	}
	f.Search = q.Get("q")
	return f, nil
}

func isUUID(id string) bool {
	return uuidPattern.MatchString(id)
}
