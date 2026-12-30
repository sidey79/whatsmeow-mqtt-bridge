package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type ready bool

func (r ready) Ready() bool { return bool(r) }
func TestEndpoints(t *testing.T) {
	for _, tc := range []struct {
		r    ready
		path string
		want int
	}{{false, "/healthz", 200}, {false, "/readyz", 503}, {true, "/readyz", 200}} {
		s := New(3000, tc.r)
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		w := httptest.NewRecorder()
		s.s.Handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("%s: %d", tc.path, w.Code)
		}
	}
}

type unhealthy struct{ ready }

func (unhealthy) Healthy() bool { return false }

func TestHealthzFailsWhenUnhealthy(t *testing.T) {
	s := New(3000, unhealthy{})
	w := httptest.NewRecorder()
	s.s.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != 503 {
		t.Fatalf("%d", w.Code)
	}
}
