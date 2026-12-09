package relayconnections

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	PublicOrigin               string
	RuntimeGatewayPublicOrigin string
	Development                bool
}

func ConfigFromEnvironment(development bool) (Config, error) {
	config := Config{
		PublicOrigin:               strings.TrimSpace(os.Getenv("PRAXIS_RELAY_PUBLIC_ORIGIN")),
		RuntimeGatewayPublicOrigin: strings.TrimSpace(os.Getenv("PRAXIS_RUNTIME_GATEWAY_PUBLIC_ORIGIN")),
		Development:                development,
	}
	if config.PublicOrigin == "" {
		return Config{}, errors.New("PRAXIS_RELAY_PUBLIC_ORIGIN is required")
	}
	if _, err := normalizeOrigin(config.PublicOrigin, development); err != nil {
		return Config{}, err
	}
	if config.RuntimeGatewayPublicOrigin != "" {
		if _, err := normalizeRuntimeGatewayOrigin(config.RuntimeGatewayPublicOrigin, development); err != nil {
			return Config{}, err
		}
	}
	return config, nil
}

func normalizeOrigin(raw string, development bool) (*url.URL, error) {
	value, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || value.Host == "" || value.User != nil || value.RawQuery != "" || value.Fragment != "" ||
		(value.Path != "" && value.Path != "/") || value.RawPath != "" {
		return nil, errors.New("Relay public origin must be an absolute origin without path, user info, query, or fragment")
	}
	if value.Scheme != "https" && !(development && value.Scheme == "http") {
		return nil, errors.New("Relay public origin must use HTTPS")
	}
	value.Path = ""
	return value, nil
}

func normalizeRuntimeGatewayOrigin(raw string, development bool) (*url.URL, error) {
	value, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || value.Host == "" || value.User != nil || value.RawQuery != "" || value.Fragment != "" ||
		value.Path != "/api/runtime" || value.RawPath != "" {
		return nil, errors.New("Runtime Gateway public origin must be an absolute /api/runtime URL without user info, query, or fragment")
	}
	if value.Scheme != "https" && !(development && value.Scheme == "http") {
		return nil, errors.New("Runtime Gateway public origin must use HTTPS")
	}
	return value, nil
}
