package checks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/somarkn99/intelligent-deployment-verification/internal/config"
)

func newTestCheck(url string) config.HTTPCheck {
	return config.HTTPCheck{
		Name:           "test-service",
		URL:            url,
		Method:         http.MethodGet,
		ExpectedStatus: http.StatusOK,
		Timeout:        2 * time.Second,
	}
}

func TestHTTPCheckSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	checker := NewHTTPChecker()

	result := checker.Check(
		context.Background(),
		newTestCheck(server.URL),
	)

	if result.Status != StatusPass {
		t.Fatalf("expected PASS, got %s: %s",
			result.Status, result.Error)
	}

	if result.ActualStatus != 200 {
		t.Errorf("expected 200, got %d", result.ActualStatus)
	}

	if result.Duration <= 0 {
		t.Error("expected positive duration")
	}

	if result.Error != "" {
		t.Errorf("unexpected error: %s", result.Error)
	}
}

func TestHTTPCheckUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		},
	))
	defer server.Close()

	checker := NewHTTPChecker()

	result := checker.Check(
		context.Background(),
		newTestCheck(server.URL),
	)

	if result.Status != StatusFail {
		t.Fatalf("expected FAIL, got %s", result.Status)
	}

	if result.ActualStatus != 503 {
		t.Errorf("expected 503, got %d", result.ActualStatus)
	}

	if result.Error == "" {
		t.Error("expected an error message")
	}
}

func TestHTTPCheckTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		},
	))
	defer server.Close()

	check := newTestCheck(server.URL)
	check.Timeout = 50 * time.Millisecond

	checker := NewHTTPChecker()

	result := checker.Check(context.Background(), check)

	if result.Status != StatusError {
		t.Fatalf("expected ERROR, got %s", result.Status)
	}

	if result.Error == "" {
		t.Error("expected timeout error")
	}
}

func TestHTTPCheckRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/login" {
				w.WriteHeader(http.StatusOK)
				return
			}

			http.Redirect(w, r, "/login", http.StatusFound)
		},
	))
	defer server.Close()

	checker := NewHTTPChecker()

	result := checker.Check(
		context.Background(),
		newTestCheck(server.URL),
	)

	if result.Status != StatusFail {
		t.Fatalf("expected FAIL, got %s", result.Status)
	}

	if result.ActualStatus != 302 {
		t.Errorf("expected 302, got %d", result.ActualStatus)
	}
}

func TestHTTPCheckInvalidURL(t *testing.T) {
	check := newTestCheck("http://[invalid")

	checker := NewHTTPChecker()

	result := checker.Check(context.Background(), check)

	if result.Status != StatusError {
		t.Fatalf("expected ERROR, got %s", result.Status)
	}
}

func TestHTTPCheckCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := NewHTTPChecker()

	check := newTestCheck("http://localhost")

	result := checker.Check(ctx, check)

	if result.Status != StatusError {
		t.Fatalf("expected ERROR, got %s", result.Status)
	}
}

func TestHTTPCheckHeadMethod(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodHead {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}

			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	check := newTestCheck(server.URL)
	check.Method = http.MethodHead

	checker := NewHTTPChecker()

	result := checker.Check(context.Background(), check)

	if result.Status != StatusPass {
		t.Fatalf("expected PASS, got %s", result.Status)
	}
}

func TestHTTPCheckCustomExpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	))
	defer server.Close()

	check := newTestCheck(server.URL)
	check.ExpectedStatus = 204

	checker := NewHTTPChecker()

	result := checker.Check(context.Background(), check)

	if result.Status != StatusPass {
		t.Fatalf("expected PASS, got %s", result.Status)
	}
}
