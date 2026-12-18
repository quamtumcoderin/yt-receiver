package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"yt-receiver/internal/browser"
	"yt-receiver/internal/youtube"
)

const maxBodySize = 4 << 10

type apiResponse struct {
	Status string `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

type playRequest struct {
	URL string `json:"url"`
}

type Handler struct {
	opener browser.Opener
	logger *slog.Logger
}

func NewHandler(
	token string,
	opener browser.Opener,
	logger *slog.Logger,
) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	h := &Handler{
		opener: opener,
		logger: logger,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.health)

	mux.Handle(
		"POST /api/v1/play",
		requireBearer(token, http.HandlerFunc(h.play)),
	)

	return mux
}

func (h *Handler) health(
	w http.ResponseWriter,
	r *http.Request,
) {
	writeJSON(w, http.StatusOK, apiResponse{
		Status: "ok",
	})
}

func (h *Handler) play(
	w http.ResponseWriter,
	r *http.Request,
) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))

	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, apiResponse{
			Error: "content_type_must_be_application_json",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request playRequest

	if err := decoder.Decode(&request); err != nil {
		if isBodyTooLarge(err) {
			writeJSON(w, http.StatusRequestEntityTooLarge, apiResponse{
				Error: "request_body_too_large",
			})
			return
		}

		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "invalid_json",
		})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if isBodyTooLarge(err) {
			writeJSON(w, http.StatusRequestEntityTooLarge, apiResponse{
				Error: "request_body_too_large",
			})
		}

		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "unexpected_json_content",
		})
		return
	}

	validURL, err := youtube.Validate(request.URL)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Error: "invalid_youtube_url",
		})
		return
	}

	if err := h.opener.Open(validURL); err != nil {
		h.logger.Error(
			"browser launch failed",
			"error", err,
		)

		writeJSON(w, http.StatusInternalServerError, apiResponse{
			Error: "browser_launch_failed",
		})
		return
	}

	h.logger.Info(
		"YouTube URL sent to browser",
		"remote_addr", r.RemoteAddr,
	)

	writeJSON(w, http.StatusAccepted, apiResponse{
		Status: "opening",
	})
}

func isBodyTooLarge(err error) bool {
	var maxErr *http.MaxBytesError

	return errors.As(err, &maxErr)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	payload apiResponse,
) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}
