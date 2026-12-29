package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type workingDB struct{}

func (workingDB) PingContext(context.Context) error { return nil }

func TestHealthCheckIsAvailable(t *testing.T) {
	rec := httptest.NewRecorder()
	New(workingDB{}, nil, nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
