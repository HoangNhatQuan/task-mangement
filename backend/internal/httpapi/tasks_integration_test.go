package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"taskapp/internal/httpapi"
	"taskapp/internal/store"
)

type taskDTO struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

type taskEnvelopeDTO struct {
	Data taskDTO `json:"data"`
}

type listEnvelopeDTO struct {
	Data []taskDTO `json:"data"`
}

type errorEnvelopeDTO struct {
	Error struct {
		Code   string            `json:"code"`
		Fields map[string]string `json:"fields"`
	} `json:"error"`
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://localhost:5432/taskapp_test?sslmode=disable"
	}
	ctx := context.Background()

	st, err := store.New(ctx, dsn)
	if err != nil {
		t.Skipf("skipping integration test: no test database reachable (%v)", err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("clean pool: %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE tasks"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	pool.Close()

	srv := httptest.NewServer(httpapi.NewRouter(st, httpapi.Options{}))
	t.Cleanup(func() {
		srv.Close()
		st.Close()
	})
	return srv
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	buf, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func TestCreateThenListRemainsConsistent(t *testing.T) {
	srv := newTestServer(t)

	resp := postJSON(t, srv.URL+"/api/tasks", map[string]string{"title": "Buy milk", "priority": "high"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}
	var created taskEnvelopeDTO
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if created.Data.Status != "todo" {
		t.Fatalf("new task status = %q, want todo", created.Data.Status)
	}
	if created.Data.ID == "" {
		t.Fatal("created task missing id")
	}

	listResp, err := http.Get(srv.URL + "/api/tasks")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	defer listResp.Body.Close()
	var list listEnvelopeDTO
	if err := json.NewDecoder(listResp.Body).Decode(&list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ID != created.Data.ID || list.Data[0].Title != "Buy milk" {
		t.Fatalf("list does not reflect the created task: %+v", list.Data)
	}
}

func TestStatusTransitionRules(t *testing.T) {
	srv := newTestServer(t)

	resp := postJSON(t, srv.URL+"/api/tasks", map[string]string{"title": "Ship it"})
	var created taskEnvelopeDTO
	json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	id := created.Data.ID

	// Skipping a step (todo -> done) must be rejected.
	skip := postJSON(t, srv.URL+"/api/tasks/"+id+"/status", map[string]string{"status": "done"})
	defer skip.Body.Close()
	if skip.StatusCode != http.StatusConflict {
		t.Fatalf("todo->done status = %d, want 409", skip.StatusCode)
	}
	var skipErr errorEnvelopeDTO
	json.NewDecoder(skip.Body).Decode(&skipErr)
	if skipErr.Error.Code != "invalid_transition" {
		t.Fatalf("error code = %q, want invalid_transition", skipErr.Error.Code)
	}

	// Legal single step (todo -> in_progress) must succeed.
	ok := postJSON(t, srv.URL+"/api/tasks/"+id+"/status", map[string]string{"status": "in_progress"})
	defer ok.Body.Close()
	if ok.StatusCode != http.StatusOK {
		t.Fatalf("todo->in_progress status = %d, want 200", ok.StatusCode)
	}

	// Regressing (in_progress -> todo) must be rejected.
	back := postJSON(t, srv.URL+"/api/tasks/"+id+"/status", map[string]string{"status": "todo"})
	defer back.Body.Close()
	if back.StatusCode != http.StatusConflict {
		t.Fatalf("in_progress->todo status = %d, want 409", back.StatusCode)
	}
}

func TestCreateRejectsMissingTitle(t *testing.T) {
	srv := newTestServer(t)

	resp := postJSON(t, srv.URL+"/api/tasks", map[string]string{"title": "   "})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", resp.StatusCode)
	}
	var e errorEnvelopeDTO
	json.NewDecoder(resp.Body).Decode(&e)
	if e.Error.Code != "validation" || e.Error.Fields["title"] == "" {
		t.Fatalf("expected validation error on title, got %+v", e.Error)
	}
}
