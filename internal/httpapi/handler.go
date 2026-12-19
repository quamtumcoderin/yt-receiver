package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"yt-receiver/internal/playback"
	"yt-receiver/internal/youtube"
)

const maxBodySize = 4 << 10

type apiResponse struct {
	Status  string         `json:"status,omitempty"`
	Error   string         `json:"error,omitempty"`
	Item    *playback.Item `json:"item,omitempty"`
	Removed int            `json:"removed,omitempty"`
}

type playRequest struct {
	URL string `json:"url"`
}

type Handler struct {
	manager *playback.Manager
	logger  *slog.Logger
}

func NewHandler(
	token string,
	manager *playback.Manager,
	logger *slog.Logger,
) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	h := &Handler{
		manager: manager,
		logger:  logger,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.health)

	mux.Handle(
		"POST /api/v1/play",
		requireBearer(token, http.HandlerFunc(h.play)),
	)

	mux.Handle(
		"GET /api/v1/playback",
		requireBearer(token, http.HandlerFunc(h.playbackState)),
	)

	mux.Handle(
		"POST /api/v1/playback/next",
		requireBearer(token, http.HandlerFunc(h.next)),
	)

	mux.Handle(
		"DELETE /api/v1/playback/queue",
		requireBearer(token, http.HandlerFunc(h.clearQueue)),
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
	mediaType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)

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
			return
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

	item, err := h.manager.Enqueue(validURL)

	if errors.Is(err, playback.ErrQueueFull) {
		writeJSON(w, http.StatusTooManyRequests, apiResponse{
			Error: "queue_full",
		})
		return
	}

	if err != nil {
		h.logger.Error(
			"could not enqueue video",
			"error", err,
		)

		writeJSON(w, http.StatusInternalServerError, apiResponse{
			Error: "playback_operation_failed",
			Item:  &item,
		})
		return
	}

	h.logger.Info(
		"video added to playback manager",
		"item_id", item.ID,
		"status", item.Status,
		"remote_addr", r.RemoteAddr,
	)

	writeJSON(w, http.StatusAccepted, apiResponse{
		Status: string(item.Status),
		Item:   &item,
	})
}

func (h *Handler) playbackState(
	w http.ResponseWriter,
	r *http.Request,
) {
	snapshot := h.manager.Snapshot()

	writeJSON(w, http.StatusOK, snapshot)
}

func (h *Handler) next(
	w http.ResponseWriter,
	r *http.Request,
) {
	item, err := h.manager.Next()

	if errors.Is(err, playback.ErrQueueEmpty) {
		writeJSON(w, http.StatusConflict, apiResponse{
			Error: "queue_empty",
		})
		return
	}

	if err != nil {
		h.logger.Error(
			"could not advance playback",
			"error", err,
		)

		writeJSON(w, http.StatusInternalServerError, apiResponse{
			Error: "playback_operation_failed",
			Item:  item,
		})
		return
	}

	if item == nil {
		writeJSON(w, http.StatusOK, apiResponse{
			Status: "idle",
		})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{
		Status: string(item.Status),
		Item:   item,
	})
}

func (h *Handler) clearQueue(
	w http.ResponseWriter,
	r *http.Request,
) {
	removed := h.manager.ClearQueue()

	writeJSON(w, http.StatusOK, apiResponse{
		Status:  "cleared",
		Removed: removed,
	})
}

func isBodyTooLarge(err error) bool {
	var maxErr *http.MaxBytesError

	return errors.As(err, &maxErr)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	payload any,
) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}
