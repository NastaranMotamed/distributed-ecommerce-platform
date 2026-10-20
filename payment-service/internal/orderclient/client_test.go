package orderclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPOrderClient(t *testing.T) {
	for _, tc := range []struct{ status, want int }{{200, 0}, {401, 401}, {403, 403}, {404, 404}, {409, 409}, {500, 503}, {302, 503}} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer fake-test-token" || r.URL.Path != "/api/v1/orders/7" {
					t.Error("request contract mismatch")
				}
				w.WriteHeader(tc.status)
				w.Write([]byte(`{"order":{"ID":7,"UserID":9,"Status":"pending_payment","TotalMinor":1250,"Currency":"usd"}}`))
			}))
			defer srv.Close()
			o, err := New(srv.URL).GetOrder(context.Background(), "Bearer fake-test-token", 7)
			if tc.want == 0 {
				if err != nil || o.UserID != 9 {
					t.Fatal(err)
				}
				return
			}
			var e *Error
			if !errors.As(err, &e) || e.Status != tc.want {
				t.Fatal(err)
			}
		})
	}
}
func TestHTTPTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := New(srv.URL).GetOrder(ctx, "Bearer test", 1)
	var e *Error
	if !errors.As(err, &e) || e.Status != 504 {
		t.Fatal(err)
	}
}
func TestInvalidResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"order":{"ID":999}}`)) }))
	defer srv.Close()
	_, err := New(srv.URL).GetOrder(context.Background(), "Bearer test", 1)
	var e *Error
	if !errors.As(err, &e) || e.Status != 503 {
		t.Fatal(err)
	}
}
