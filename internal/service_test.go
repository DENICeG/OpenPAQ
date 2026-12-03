// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"openPAQ/internal/types"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/prometheus/client_golang/prometheus"
)

// useFreshPrometheusRegistry replaces the global Prometheus registry, because
// setupWebserver registers its metrics globally and a second registration panics.
func useFreshPrometheusRegistry(t *testing.T) {
	t.Helper()
	oldRegisterer, oldGatherer := prometheus.DefaultRegisterer, prometheus.DefaultGatherer
	reg := prometheus.NewRegistry()
	prometheus.DefaultRegisterer = reg
	prometheus.DefaultGatherer = reg
	t.Cleanup(func() {
		prometheus.DefaultRegisterer = oldRegisterer
		prometheus.DefaultGatherer = oldGatherer
	})
}

// newServiceForTest creates a service via NewService. The listen address is invalid,
// so starting the webserver fails immediately instead of blocking, and no port is opened.
func newServiceForTest(t *testing.T, config ServiceConfig) *Service {
	t.Helper()
	gin.SetMode(gin.TestMode)
	useFreshPrometheusRegistry(t)
	t.Chdir("..") // setupWebserver loads ./docs/docs/openAPI

	config.Webserver.ListenAddress = "invalid-address"
	return NewService(&config, testMatcherConfig, types.NominatimConfig{
		Url:       "http://nominatim.invalid",
		Languages: []string{"de", "en"},
	})
}

func get(s *Service, path string, header http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	s.engine.ServeHTTP(rec, req)
	return rec
}

func TestNewServiceRoutes(t *testing.T) {
	s := newServiceForTest(t, ServiceConfig{Version: "9.9.9"})

	if s.listMatcher != nil {
		t.Error("list matcher created although ClickHouse is disabled")
	}
	if s.mc != nil {
		t.Error("cache client created although caching is disabled")
	}

	t.Run("root", func(t *testing.T) {
		if rec := get(s, "/", nil); rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("version", func(t *testing.T) {
		rec := get(s, "/version", nil)
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["version"] != "9.9.9" {
			t.Errorf("version = %q, want %q", body["version"], "9.9.9")
		}
	})

	t.Run("metrics", func(t *testing.T) {
		// make sure a labelled metric exists, otherwise the vector is not exported
		allRequests.WithLabelValues("metrics-test").Inc()

		rec := get(s, "/metrics", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), "datascience_processed_requests") {
			t.Errorf("metrics do not contain datascience_processed_requests:\n%s", rec.Body.String())
		}
	})

	t.Run("openapi spec", func(t *testing.T) {
		rec := get(s, "/api/doc/api.yaml", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), "openapi") {
			t.Error("api.yaml does not look like an OpenAPI document")
		}
	})

	t.Run("check without jwt", func(t *testing.T) {
		// the input validation answers without calling Nominatim
		rec := get(s, "/api/v1/check?country_code=deu", nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("start fails with invalid address", func(t *testing.T) {
		if err := s.Start(); err == nil {
			t.Error("Start() error = nil, want error for an invalid listen address")
		}
	})
}

func TestNewServiceWithJwtTlsAndCache(t *testing.T) {
	s := newServiceForTest(t, ServiceConfig{
		Version: "9.9.9",
		Webserver: WebserverConfig{
			UseJWT:          true,
			JwtSigningKey:   jwtKey,
			UseTLS:          true,
			TLSCertFilePath: "does-not-exist.crt",
			TLSKeyFilePath:  "does-not-exist.key",
		},
		UseCaching: true,
		CacheUrl:   "127.0.0.1:1",
	})

	if s.mc == nil {
		t.Error("cache client not created although caching is enabled")
	}

	if rec := get(s, "/api/v1/check?country_code=deu", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("status without token = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "service-test"}).SignedString(jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	header := http.Header{"Authorization": {"Bearer " + token}}
	if rec := get(s, "/api/v1/check?country_code=deu", header); rec.Code != http.StatusBadRequest {
		t.Errorf("status with token = %d, want %d (input validation)", rec.Code, http.StatusBadRequest)
	}

	// public routes do not need a token
	if rec := get(s, "/version", nil); rec.Code != http.StatusOK {
		t.Errorf("/version status = %d, want %d", rec.Code, http.StatusOK)
	}

	if err := s.Start(); err == nil {
		t.Error("Start() error = nil, want error for an invalid listen address")
	}
}
