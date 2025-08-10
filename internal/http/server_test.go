package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/helios/internal/models"
	"github.com/example/helios/internal/store"
)

func TestHealth(t *testing.T) {
	db, _ := store.Open(":memory:")
	s := NewServer(db)
	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rr := httptest.NewRecorder()
	s.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK { t.Fatalf("want 200 got %d", rr.Code) }
}

func TestTaskCRUD(t *testing.T) {
	db, _ := store.Open(":memory:")
	s := NewServer(db)

	body, _ := json.Marshal(models.NewTask{Title: "Test"})
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	s.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated { t.Fatalf("create got %d", rr.Code) }

	req2 := httptest.NewRequest(http.MethodGet, "/v1/tasks", nil)
	rr2 := httptest.NewRecorder()
	s.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK { t.Fatalf("list got %d", rr2.Code) }
}
