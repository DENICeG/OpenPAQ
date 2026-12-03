// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

// allEnvVars are all variables main reads.
var allEnvVars = []string{
	"CLICKHOUSE_ENABLED", "CLICKHOUSE_DB_USERNAME", "CLICKHOUSE_DB_PASSWORD", "CLICKHOUSE_DB_HOST",
	"CLICKHOUSE_DB_PORT", "CLICKHOUSE_DB_DATABASE", "CLICKHOUSE_DB_TABLE",
	"USE_TLS", "TLS_KEY_FILE_PATH", "TLS_CERT_FILE_PATH",
	"USE_JWT", "JWT_SIGNING_KEY",
	"WEBSERVER_LISTEN_ADDRESS", "NOMINATIM_ADDRESS",
	"CACHE_ENABLED", "CACHE_URL", "VERSION",
	"LOG_LEVEL", "LOG_FORMAT",
}

// setEnv sets exactly the given variables; all other variables main reads are unset.
// The previous environment is restored after the test.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range allEnvVars {
		t.Setenv(key, "") // registers the restore
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	for key, value := range env {
		t.Setenv(key, value)
	}
}

// minimalEnv starts the service without ClickHouse, TLS, JWT and cache. The listen
// address is invalid, so the webserver fails immediately and main returns.
func minimalEnv() map[string]string {
	return map[string]string{
		"CLICKHOUSE_ENABLED":       "false",
		"USE_TLS":                  "false",
		"USE_JWT":                  "false",
		"WEBSERVER_LISTEN_ADDRESS": "invalid-address",
		"NOMINATIM_ADDRESS":        "http://nominatim.invalid",
		"CACHE_ENABLED":            "false",
		"VERSION":                  "test",
		"LOG_LEVEL":                "error",
	}
}

func with(env map[string]string, kv ...string) map[string]string {
	res := map[string]string{}
	for k, v := range env {
		res[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		res[kv[i]] = kv[i+1]
	}
	return res
}

func without(env map[string]string, keys ...string) map[string]string {
	res := with(env)
	for _, k := range keys {
		delete(res, k)
	}
	return res
}

// captureLog redirects the logrus output for the duration of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	out, formatter, level := log.StandardLogger().Out, log.StandardLogger().Formatter, log.GetLevel()
	log.SetOutput(&buf)
	t.Cleanup(func() {
		log.SetOutput(out)
		log.SetFormatter(formatter)
		log.SetLevel(level)
	})
	return &buf
}

func TestLookupEnv(t *testing.T) {
	t.Setenv("OPENPAQ_TEST_VAR", "value")
	if got := lookupEnv("OPENPAQ_TEST_VAR"); got != "value" {
		t.Errorf("lookupEnv() = %q, want %q", got, "value")
	}

	t.Setenv("OPENPAQ_TEST_EMPTY", "")
	if got := lookupEnv("OPENPAQ_TEST_EMPTY"); got != "" {
		t.Errorf("lookupEnv() = %q, want empty string for a set but empty variable", got)
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("lookupEnv() did not panic for a missing variable")
		}
		if msg := fmt.Sprint(r); msg != "ENVVAR: OPENPAQ_TEST_MISSING is not set" {
			t.Errorf("panic = %q", msg)
		}
	}()
	err := os.Unsetenv("OPENPAQ_TEST_MISSING")
	if err != nil {
		return
	}
	lookupEnv("OPENPAQ_TEST_MISSING")
}

func TestSetupLogger(t *testing.T) {
	captureLog(t)

	tests := []struct {
		name       string
		format     string
		level      log.Level
		wantFormat string
	}{
		{name: "text", format: "text", level: log.InfoLevel, wantFormat: "*logrus.TextFormatter"},
		{name: "json", format: "json", level: log.WarnLevel, wantFormat: "*logrus.JSONFormatter"},
		{name: "default is json", format: "", level: log.ErrorLevel, wantFormat: "*logrus.JSONFormatter"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("LOG_FORMAT", test.format)

			setupLogger(test.level)

			if got := fmt.Sprintf("%T", log.StandardLogger().Formatter); got != test.wantFormat {
				t.Errorf("formatter = %s, want %s", got, test.wantFormat)
			}
			if log.GetLevel() != test.level {
				t.Errorf("level = %v, want %v", log.GetLevel(), test.level)
			}
			if log.StandardLogger().Out != os.Stdout {
				t.Error("log output is not stdout")
			}
		})
	}
}

func TestConfigureLogging(t *testing.T) {
	captureLog(t)

	tests := []struct {
		name       string
		level      string
		format     string
		wantLevel  log.Level
		wantFormat string
	}{
		{name: "info as json", level: "info", format: "", wantLevel: log.InfoLevel, wantFormat: "*logrus.JSONFormatter"},
		{name: "warning as text", level: "warning", format: "text", wantLevel: log.WarnLevel, wantFormat: "*logrus.TextFormatter"},
		{name: "upper case level", level: "ERROR", format: "", wantLevel: log.ErrorLevel, wantFormat: "*logrus.JSONFormatter"},
		{name: "invalid level falls back to debug", level: "verbose", format: "", wantLevel: log.DebugLevel, wantFormat: "*logrus.JSONFormatter"},
		{name: "empty level falls back to debug", level: "", format: "", wantLevel: log.DebugLevel, wantFormat: "*logrus.JSONFormatter"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", test.level)
			t.Setenv("LOG_FORMAT", test.format)

			configureLogging()

			if log.GetLevel() != test.wantLevel {
				t.Errorf("level = %v, want %v", log.GetLevel(), test.wantLevel)
			}
			if got := fmt.Sprintf("%T", log.StandardLogger().Formatter); got != test.wantFormat {
				t.Errorf("formatter = %s, want %s", got, test.wantFormat)
			}
		})
	}
}

func TestMainStartsService(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{name: "minimal", env: minimalEnv()},
		{name: "flags as 0", env: with(minimalEnv(), "CLICKHOUSE_ENABLED", "0", "USE_TLS", "0", "USE_JWT", "0", "CACHE_ENABLED", "0")},
		{name: "tls, jwt and cache", env: with(minimalEnv(),
			"USE_TLS", "true", "TLS_KEY_FILE_PATH", "does-not-exist.key", "TLS_CERT_FILE_PATH", "does-not-exist.crt",
			"USE_JWT", "1", "JWT_SIGNING_KEY", "secret",
			"CACHE_ENABLED", "TRUE", "CACHE_URL", "127.0.0.1:1")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			t.Chdir("..") // the webserver loads ./docs/docs/openAPI
			setEnv(t, test.env)

			// setupWebserver registers metrics globally, a second registration would panic
			oldRegisterer, oldGatherer := prometheus.DefaultRegisterer, prometheus.DefaultGatherer
			reg := prometheus.NewRegistry()
			prometheus.DefaultRegisterer, prometheus.DefaultGatherer = reg, reg
			t.Cleanup(func() { prometheus.DefaultRegisterer, prometheus.DefaultGatherer = oldRegisterer, oldGatherer })

			captureLog(t)
			hook := logtest.NewGlobal()
			t.Cleanup(func() { log.StandardLogger().ReplaceHooks(make(log.LevelHooks)) })

			main()

			logged := false
			for _, entry := range hook.AllEntries() {
				if entry.Level == log.ErrorLevel && strings.Contains(entry.Message, "missing port in address") {
					logged = true
				}
			}
			if !logged {
				t.Errorf("expected the start error to be logged, got %d entries", len(hook.AllEntries()))
			}
		})
	}
}

func TestMainPanicsOnMissingConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		missing string
	}{
		{name: "clickhouse flag", env: without(minimalEnv(), "CLICKHOUSE_ENABLED"), missing: "CLICKHOUSE_ENABLED"},
		{name: "clickhouse credentials", env: with(minimalEnv(), "CLICKHOUSE_ENABLED", "true"), missing: "CLICKHOUSE_DB_USERNAME"},
		{name: "tls flag", env: without(minimalEnv(), "USE_TLS"), missing: "USE_TLS"},
		{name: "tls key", env: with(minimalEnv(), "USE_TLS", "true"), missing: "TLS_KEY_FILE_PATH"},
		{name: "tls cert", env: with(minimalEnv(), "USE_TLS", "true", "TLS_KEY_FILE_PATH", "key"), missing: "TLS_CERT_FILE_PATH"},
		{name: "jwt flag", env: without(minimalEnv(), "USE_JWT"), missing: "USE_JWT"},
		{name: "jwt key", env: with(minimalEnv(), "USE_JWT", "true"), missing: "JWT_SIGNING_KEY"},
		{name: "listen address", env: without(minimalEnv(), "WEBSERVER_LISTEN_ADDRESS"), missing: "WEBSERVER_LISTEN_ADDRESS"},
		{name: "nominatim address", env: without(minimalEnv(), "NOMINATIM_ADDRESS"), missing: "NOMINATIM_ADDRESS"},
		{name: "cache flag", env: without(minimalEnv(), "CACHE_ENABLED"), missing: "CACHE_ENABLED"},
		{name: "cache url", env: with(minimalEnv(), "CACHE_ENABLED", "true"), missing: "CACHE_URL"},
		{name: "version", env: without(minimalEnv(), "VERSION"), missing: "VERSION"},
		{name: "log level", env: without(minimalEnv(), "LOG_LEVEL"), missing: "LOG_LEVEL"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setEnv(t, test.env)

			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("main() did not panic")
				}
				want := fmt.Sprintf("ENVVAR: %s is not set", test.missing)
				if msg := fmt.Sprint(r); msg != want {
					t.Errorf("panic = %q, want %q", msg, want)
				}
			}()
			main()
		})
	}
}
