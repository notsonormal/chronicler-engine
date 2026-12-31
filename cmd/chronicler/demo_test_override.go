//go:build chronicler_browser_test

package main

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func applyTestDemoOverrides(cfg *bootstrap.Config, lookupEnv func(string) (string, bool)) {
	if cfg == nil || !cfg.Demo.Enabled || lookupEnv == nil {
		return
	}
	if baseURL, ok := lookupEnv("CHRONICLER_TEST_DEMO_BASE_URL"); ok {
		if trimmed := strings.TrimSpace(baseURL); trimmed != "" {
			cfg.Demo.BaseURLOverride = trimmed
		}
	}
	if visitorBaseURL, ok := lookupEnv("CHRONICLER_TEST_DEMO_VISITOR_BASE_URL"); ok {
		if trimmed := strings.TrimSpace(visitorBaseURL); trimmed != "" {
			if target, err := url.Parse(trimmed); err == nil && target.Scheme != "" && target.Host != "" {
				cfg.Demo.HTTPClient = &http.Client{
					Transport: demoHostRewriteTransport{target: target},
				}
			}
		}
	}
}

type demoHostRewriteTransport struct {
	target *url.URL
}

func (t demoHostRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == "openrouter.ai" || req.URL.Host == "opencode.ai" {
		clone := req.Clone(req.Context())
		u := *req.URL
		u.Scheme = t.target.Scheme
		u.Host = t.target.Host
		clone.URL = &u
		clone.Host = t.target.Host
		return http.DefaultTransport.RoundTrip(clone)
	}
	return http.DefaultTransport.RoundTrip(req)
}
