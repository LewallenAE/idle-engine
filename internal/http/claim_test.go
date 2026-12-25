package httpapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClaimHTTP(t *testing.T) {
	calls := 0
	mux := NewClaimMux(NewClaimHandler(func(ctx context.Context, id int64, key string) error {
		calls++
		deadline, ok := ctx.Deadline()
		if id != 1 || !ok || time.Until(deadline) > 3*time.Second {
			t.Fatalf("id=%d deadline=%v", id, deadline)
		}
		if key == "failure" {
			return errors.New("private database error")
		}
		if key != "repeat" {
			t.Fatalf("unexpected key %q", key)
		}
		return nil
	}))
	for _, tc := range []struct {
		method, path, key string
		status, calls     int
	}{
		{"POST", "/claims/nope", "repeat", 400, 0},
		{"POST", "/claims/0", "repeat", 400, 0},
		{"POST", "/claims/1", "", 400, 0},
		{"POST", "/claims/1", strings.Repeat("a", 129), 400, 0},
		{"GET", "/claims/1", "repeat", 405, 0},
		{"POST", "/claims/1", "repeat", 204, 1},
		{"POST", "/claims/1", "repeat", 204, 2},
		{"POST", "/claims/1", "failure", 500, 3},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Idempotency-Key", tc.key)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.status || calls != tc.calls || strings.Contains(rec.Body.String(), "private") {
			t.Fatalf("%s %s: status=%d calls=%d body=%q", tc.method, tc.path, rec.Code, calls, rec.Body.String())
		}
	}
}
