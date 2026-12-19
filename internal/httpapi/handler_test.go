package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"yt-receiver/internal/playback"
)

const testToken = "0123456789abcdef0123456789abcdef"

type fakeOpener struct {
	targets []string
}

func (f *fakeOpener) Open(target string) error {
	f.targets = append(f.targets, target)
	return nil
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	opener := &fakeOpener{}

	manager, err := playback.NewManager(
		opener,
		playback.Options{},
	)

	if err != nil {
		t.Fatal(err)
	}

	logger := slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)

	return NewHandler(testToken, manager, logger)
}

func performRequest(
	t *testing.T,
	handler http.Handler,
	method string,
	path string,
	body string,
	authenticated bool,
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	if authenticated {
		request.Header.Set(
			"Authorization",
			"Bearer "+testToken,
		)
	}

	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	return response
}

func TestPlaybackEndpoints(t *testing.T) {
	handler := newTestHandler(t)

	// Add first video.
	response := performRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/play",
		`{"url":"https://youtu.be/video1"}`,
		true,
	)

	if response.Code != http.StatusAccepted {
		t.Fatalf("unexpected status: %d", response.Code)
	}

	var first struct {
		Status string        `json:"status"`
		Item   playback.Item `json:"item"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}

	if first.Status != string(playback.StatusOpened) {
		t.Fatal("first video should open immediately")
	}

	// Add second video.
	response = performRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/play",
		`{"url":"https://youtu.be/video2"}`,
		true,
	)

	var second struct {
		Status string        `json:"status"`
		Item   playback.Item `json:"item"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}

	if second.Status != string(playback.StatusQueued) {
		t.Fatal("second video should be queued")
	}

	// Check playback state.
	response = performRequest(
		t,
		handler,
		http.MethodGet,
		"/api/v1/playback",
		"",
		true,
	)

	var snapshot playback.Snapshot

	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil {
		t.Fatal(err)
	}

	if snapshot.Current == nil || snapshot.Current.ID != first.Item.ID {
		t.Fatal("unexpected current video")
	}

	if len(snapshot.Queue) != 1 {
		t.Fatal("expected one queued video")
	}

	// Advance to second video.
	response = performRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/playback/next",
		"",
		true,
	)

	var next struct {
		Status string        `json:"status"`
		Item   playback.Item `json:"item"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &next); err != nil {
		t.Fatal(err)
	}

	if next.Item.ID != second.Item.ID {
		t.Fatal("unexpected next video")
	}

	// Add two more pending videos.
	for _, id := range []string{"video3", "video4"} {
		body := `{"url":"https://youtu.be/` + id + `"}`

		response = performRequest(
			t,
			handler,
			http.MethodPost,
			"/api/v1/play",
			body,
			true,
		)

		if response.Code != http.StatusAccepted {
			t.Fatal("could not enqueue video")
		}
	}

	// Clear pending queue.
	response = performRequest(
		t,
		handler,
		http.MethodDelete,
		"/api/v1/playback/queue",
		"",
		true,
	)

	var cleared struct {
		Status  string `json:"status"`
		Removed int    `json:"removed"`
	}

	if err := json.Unmarshal(response.Body.Bytes(), &cleared); err != nil {
		t.Fatal(err)
	}

	if cleared.Removed != 2 {
		t.Fatalf("expected 2 removed items, got %d", cleared.Removed)
	}
}

func TestPlayRequiresAuthentication(t *testing.T) {
	handler := newTestHandler(t)

	response := performRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/play",
		`{"url":"https://youtu.be/video1"}`,
		false,
	)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected 401, got %d",
			response.Code,
		)
	}
}
