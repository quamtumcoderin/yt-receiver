package config

import (
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct {
	Addr 		string
	Token 		string
	Browser		string
	TLSCertFile string
	TLSKeyFile 	string
}

func Load() (Config, error) {
	cfg := Config{
		Addr: 			envOrDefault("YT_RECEIVER_ADDR", "127.0.0.1:8787"),
		Token: 			os.Getenv("YT_RECEIVER_TOKEN"),
		Browser: 		envOrDefault("YT_RECEIVER_BROWSER", "xdg-open"),
		TLSCertFile: 	strings.TrimSpace(os.Getenv("YT_RECEIVER_TLS_CERT")),
		TLSKeyFile: 	strings.TrimSpace(os.Getenv("YT_RECEIVER_TLS_KEY")),
	}

	if _, _, err := net.SplitHostPort(cfg.Addr); err != nil {
		return Config{}, fmt.Errorf("invalid listen address: %w", err)
	}

	if len(cfg.Token) < 32 || strings.ContainsAny(cfg.Token, " \t\r\n") {
		return Config{}, fmt.Errorf(
			"YT_RECEIVER_TOKEN must contain at least 32 characters without whitespace",
		)
	}

	if (cfg.TLSCertFile == "") != (cfg.TLSKeyFile == "") {
		return Config{}, fmt.Errorf(
			"TLS certificate and key must be configured together",
		)
	}

	host, _, _ := net.SplitHostPort(cfg.Addr)

	if !isLoopback(host) && cfg.TLSCertFile != "" {
		return cfg, fmt.Errorf(
			"TLS is required when listening on a network interface",
		)
	}

	return cfg, nil
}

func envOrDefault(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))

	if value == "" {
		return fallback
	}

	return value
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}
