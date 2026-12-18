package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeOpener struct {
	target string
}

func (f *fakeOpener) Open(target string) error {
	f.target = target
	return nil
}

func TestPlayHandler(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef"

	opener := &fakeOpener{}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	handler := NewHandler(token, opener, logger)

	body := `{"url":"https://youtu.be/abc123"}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/play",
		strings.NewReader(body),
	)

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusAccepted,
			response.Code,
		)
	}

	if opener.target != "https://youtu.be/abc123" {
		t.Fatalf("unexpected URL: %s", opener.target)
	}
}

func TestPlayRequiresAuthentication(t *testing.T) {
	const token = "0123456789adbcdef0123456789abcdef"

	opener := &fakeOpener{}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	handler := NewHandler(token, opener, logger)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/play",
		strings.NewReader(`{"url":"https://youtu.be/abc123"}`),
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			response.Code,
		)
	}

	if opener.target != "" {
		t.Fatal("browser should not be called without authentication")
	}
}
