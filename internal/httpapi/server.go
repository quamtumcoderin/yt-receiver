package httpapi

import (
	"crypto/tls"
	"log/slog"
	"net/http"
	"time"
	"yt-receiver/internal/browser"
)

func NewServer(
	addr string,
	token string,
	opener browser.Opener,
	logger *slog.Logger,
) *http.Server {
	return &http.Server{
		Addr:    addr,

		Handler: NewHandler(
			token,
			opener,
			logger,
		),

		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:   60 * time.Second,

		MaxHeaderBytes: 16 << 10,

		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}
}
