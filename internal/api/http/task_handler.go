package httpapi

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/chrona/chrona/internal/api/http/middleware"
	"github.com/chrona/chrona/internal/domain"
	"io"
	"net/http"
	"strings"
)

const defaultTenant = "00000000-0000-0000-0000-000000000001"

func requestID(r *http.Request) string  { return middleware.ID(r) }
func pathID(path, prefix string) string { return strings.Trim(strings.TrimPrefix(path, prefix), "/") }
func (s Server) tasks(w http.ResponseWriter, r *http.Request) {
	tenant := defaultTenant
	switch r.Method {
	case "GET":
		items, next, err := s.Services.Tasks.List(r.Context(), tenant, queryInt(r, "limit", 50), r.URL.Query().Get("cursor"))
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, map[string]any{"items": items, "next_cursor": next})
	case "POST":
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			respondError(w, r, err)
			return
		}
		key := r.Header.Get("Idempotency-Key")
		hash := fmt.Sprintf("%x", sha256.Sum256(body))
		if key != "" {
			cached, ok, err := s.Services.Idempotency.Find(r.Context(), tenant, key, hash)
			if err != nil {
				respondError(w, r, err)
				return
			}
			if ok {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(cached.Status)
				_, _ = w.Write(cached.Body)
				return
			}
		}
		var task domain.Task
		if err = json.Unmarshal(body, &task); err != nil {
			respondError(w, r, err)
			return
		}
		created, err := s.Services.Tasks.Create(r.Context(), tenant, task)
		if err != nil {
			respondError(w, r, err)
			return
		}
		encoded, _ := json.Marshal(created)
		if key != "" {
			_ = s.Services.Idempotency.Save(r.Context(), tenant, key, r.Method, r.URL.Path, hash, 201, encoded)
		}
		respond(w, 201, created)
	default:
		respond(w, 405, nil)
	}
}
func (s Server) task(w http.ResponseWriter, r *http.Request) {
	tenant := defaultTenant
	id := pathID(r.URL.Path, "/api/v1/tasks/")
	if strings.HasSuffix(id, "/runs") {
		if r.Method != http.MethodGet {
			respond(w, http.StatusMethodNotAllowed, nil)
			return
		}
		taskID := strings.TrimSuffix(id, "/runs")
		items, next, err := s.Services.Runs.List(r.Context(), tenant, taskID, r.URL.Query().Get("status"), queryInt(r, "limit", 50), r.URL.Query().Get("cursor"))
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
		return
	}
	if strings.Contains(id, ":") {
		s.taskAction(w, r, id)
		return
	}
	switch r.Method {
	case "GET":
		item, err := s.Services.Tasks.Get(r.Context(), tenant, id)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, item)
	case "PATCH":
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			respondError(w, r, err)
			return
		}
		current, err := s.Services.Tasks.Get(r.Context(), tenant, id)
		if err != nil {
			respondError(w, r, err)
			return
		}
		var patch map[string]any
		if err := json.Unmarshal(body, &patch); err != nil {
			respondError(w, r, err)
			return
		}
		currentJSON, _ := json.Marshal(current)
		var merged map[string]any
		_ = json.Unmarshal(currentJSON, &merged)
		mergeObject(merged, patch)
		mergedJSON, _ := json.Marshal(merged)
		var task domain.Task
		if err := json.Unmarshal(mergedJSON, &task); err != nil {
			respondError(w, r, err)
			return
		}
		var version int64
		_, _ = fmt.Sscan(r.Header.Get("If-Match"), &version)
		if version == 0 {
			respondError(w, r, fmt.Errorf("If-Match version is required"))
			return
		}
		item, err := s.Services.Tasks.Update(r.Context(), tenant, id, version, task)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 200, item)
	case "DELETE":
		err := s.Services.Tasks.Delete(r.Context(), tenant, id, r.URL.Query().Get("cancel_pending") == "true")
		if err != nil {
			respondError(w, r, err)
			return
		}
		w.WriteHeader(204)
	default:
		respond(w, 405, nil)
	}
}

func mergeObject(base, patch map[string]any) {
	for key, value := range patch {
		patchChild, isPatchObject := value.(map[string]any)
		baseChild, isBaseObject := base[key].(map[string]any)
		if isPatchObject && isBaseObject {
			mergeObject(baseChild, patchChild)
			continue
		}
		base[key] = value
	}
}
func (s Server) taskAction(w http.ResponseWriter, r *http.Request, raw string) {
	tenant := defaultTenant
	taskID, action, _ := strings.Cut(raw, ":")
	switch action {
	case "enable", "disable":
		if r.Method != "POST" {
			respond(w, 405, nil)
			return
		}
		if err := s.Services.Tasks.Enable(r.Context(), tenant, taskID, action == "enable"); err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 202, map[string]string{"status": action + "d"})
	case "trigger":
		if r.Method != "POST" {
			respond(w, 405, nil)
			return
		}
		run, err := s.Services.Runs.Trigger(r.Context(), tenant, taskID, r.URL.Query().Get("force") == "true")
		if err != nil {
			respondError(w, r, err)
			return
		}
		respond(w, 201, run)
	default:
		respondError(w, r, domain.ErrNotFound)
	}
}
