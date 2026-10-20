package server

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDependencyHealth(t *testing.T) {
	for _, tc := range []struct {
		name   string
		checks []Check
		want   int
	}{{"unconfigured", nil, 503}, {"healthy", []Check{func(ctx context.Context) error {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 2*time.Second {
			t.Error("missing deadline")
		}
		return nil
	}}, 200}, {"failed", []Check{func(context.Context) error { return errors.New("private dependency detail") }}, 503}, {"nil", []Check{nil}, 503}} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			healthHandler(tc.checks...)(w, httptest.NewRequest("GET", "/health", nil))
			if w.Code != tc.want || strings.Contains(w.Body.String(), "private") {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
		})
	}
}
