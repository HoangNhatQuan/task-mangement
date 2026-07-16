package httpapi

import (
	"net/http"

	"taskapp/internal/domain"
	"taskapp/internal/store"
)

type handlers struct {
	store *store.Store
}

func (h *handlers) listTasks(w http.ResponseWriter, r *http.Request) {
	filter, err := parseFilter(r.URL.Query())
	if err != nil {
		writeError(w, err)
		return
	}
	tasks, err := h.store.List(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, taskListEnvelope{Data: tasks})
}

func (h *handlers) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	in := domain.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Priority:    domain.Priority(req.Priority),
	}
	if verr := domain.ValidateCreate(&in); verr != nil {
		writeError(w, verr)
		return
	}
	task, err := h.store.Create(r.Context(), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, taskEnvelope{Data: task})
}

func (h *handlers) getTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isUUID(id) {
		writeError(w, domain.NotFound())
		return
	}
	task, err := h.store.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, taskEnvelope{Data: task})
}

func (h *handlers) updateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isUUID(id) {
		writeError(w, domain.NotFound())
		return
	}
	var req updateTaskRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	in := domain.UpdateTaskInput{Title: req.Title, Description: req.Description}
	if req.Priority != nil {
		p := domain.Priority(*req.Priority)
		in.Priority = &p
	}
	if verr := domain.ValidateUpdate(&in); verr != nil {
		writeError(w, verr)
		return
	}
	task, err := h.store.Update(r.Context(), id, in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, taskEnvelope{Data: task})
}

func (h *handlers) changeStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isUUID(id) {
		writeError(w, domain.NotFound())
		return
	}
	var req changeStatusRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	to := domain.Status(req.Status)
	if !to.Valid() {
		writeError(w, domain.ValidationError(map[string]string{"status": "Choose a valid status."}))
		return
	}
	task, err := h.store.SetStatus(r.Context(), id, to)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, taskEnvelope{Data: task})
}

func (h *handlers) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
