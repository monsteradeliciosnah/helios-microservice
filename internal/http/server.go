package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httplog "github.com/go-chi/httplog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/example/helios/internal/models"
	"github.com/example/helios/internal/store"
)

func NewServer(db *store.DB) http.Handler {
	logger := httplog.NewLogger("helios", httplog.Options{ JSON: true, Concise: true })
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(httplog.RequestLogger(logger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Metrics
	reg := prometheus.NewRegistry()
	reg.MustRegister(prometheus.NewGoCollector())
	reg.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	r.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	r.Get("/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status":"ok"})
	})

	r.Route("/v1/tasks", func(r chi.Router) {
		r.Get("/", handleListTasks(db))
		r.Post("/", handleCreateTask(db))
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", handleGetTask(db))
			r.Patch("/", handleUpdateTask(db))
			r.Delete("/", handleDeleteTask(db))
		})
	})

	return r
}

func handleListTasks(db *store.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tasks, err := db.ListTasks(r.Context())
		if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(tasks)
	}
}

func handleCreateTask(db *store.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var nt models.NewTask
		if err := json.NewDecoder(r.Body).Decode(&nt); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest); return
		}
		t, err := db.CreateTask(r.Context(), nt)
		if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(t)
	}
}

func handleGetTask(db *store.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		t, err := db.GetTask(r.Context(), id)
		if err == store.ErrNotFound { http.Error(w, "not found", http.StatusNotFound); return }
		if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(t)
	}
}

func handleUpdateTask(db *store.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var ut models.UpdateTask
		if err := json.NewDecoder(r.Body).Decode(&ut); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest); return
		}
		t, err := db.UpdateTask(r.Context(), id, ut)
		if err == store.ErrNotFound { http.Error(w, "not found", http.StatusNotFound); return }
		if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(t)
	}
}

func handleDeleteTask(db *store.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if err := db.DeleteTask(r.Context(), id); err != nil {
			if err == store.ErrNotFound { http.Error(w, "not found", http.StatusNotFound); return }
			http.Error(w, err.Error(), http.StatusInternalServerError); return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
