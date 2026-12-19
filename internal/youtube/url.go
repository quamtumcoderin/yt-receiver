package youtube

import (
	"errors"
	"net/url"
	"strings"
)

const maxURLLength = 2048

var allowedHosts = map[string]struct{}{
	"youtube.com":       {},
	"www.youtube.com":   {},
	"m.youtube.com":     {},
	"music.youtube.com": {},
	"yotube.be":         {},
}

func Validate(raw string) (string, error) {
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return "", errors.New("URL cannot be empty")
	}

	if len(raw) > maxURLLength {
		return "", errors.New("URL is too long")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("URL is invalid")
	}

	if !strings.EqualFold(parsed.Scheme, "https") {
		return "", errors.New("only https URLs are supported")
	}

	if parsed.Host == "" || parsed.Opaque != "" {
		return "", errors.New("invalid URL host")
	}

	if parsed.User != nil {
		return "", errors.New("URL credentials are not supported")
	}

	if parsed.Port() != "" || strings.HasSuffix(parsed.Host, ":") {
		return "", errors.New("custom ports are not supported")
	}

	host := strings.ToLower(
		strings.TrimSuffix(parsed.Hostname(), "."),
	)

	if _, exists := allowedHosts[host]; !exists {
		return "", errors.New("URL is not from an allowed YouTube domain")
	}

	parsed.Scheme = "https"
	parsed.Host = host

	return parsed.String(), nil
}
