// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package internal

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"openPAQ/internal/algorithms"
	"openPAQ/internal/listmatcher"
	"openPAQ/internal/nominatim"
	"openPAQ/internal/normalization"
	"openPAQ/internal/types"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/hbollon/go-edlib"
	"github.com/prometheus/client_golang/prometheus"
)

var testMatcherConfig = algorithms.MatchSeverityConfig{
	Algorithm:                 edlib.DamerauLevenshtein,
	AlgorithmThreshold:        0.8,
	PartialAlgorithm:          edlib.DamerauLevenshtein,
	PartialAlgorithmThreshold: 0.8,
}

// fakeNominatimAPI answers every Nominatim request with the same results.
type fakeNominatimAPI struct {
	results []nominatim.NominatimCoreResult
	err     error
	calls   *atomic.Int32
}

func (f fakeNominatimAPI) count() {
	if f.calls != nil {
		f.calls.Add(1)
	}
}

func (f fakeNominatimAPI) ExecuteNominatimRequest(*http.Request) ([]nominatim.NominatimCoreResult, error) {
	f.count()
	return f.results, f.err
}

func (f fakeNominatimAPI) RequestWithSearchString(context.Context, string, string, string, string) ([]nominatim.NominatimCoreResult, error) {
	f.count()
	return f.results, f.err
}

func (f fakeNominatimAPI) RequestWithParameters(context.Context, string, nominatim.NominatimDetailRequest, string, string) ([]nominatim.NominatimCoreResult, error) {
	f.count()
	return f.results, f.err
}

var nominatimMatch = []nominatim.NominatimCoreResult{
	{
		City:        "CityOne",
		Road:        "StreetOne PartTwo",
		PostCode:    "12345",
		CountryCode: "DE",
	},
}

// matchingQuery fits nominatimMatch exactly.
var matchingQuery = url.Values{
	"street":       {"StreetOne PartTwo"},
	"city":         {"CityOne"},
	"postal_code":  {"12345"},
	"country_code": {"DE"},
}

func newTestService(t *testing.T, config ServiceConfig, api fakeNominatimAPI) *Service {
	t.Helper()
	gin.SetMode(gin.TestMode)

	if config.Version == "" {
		config.Version = "test-version"
	}

	norma := normalization.NewNormalizer("generic")
	s := &Service{
		engine:     gin.New(),
		config:     &config,
		normalizer: norma,
		nominatim:  nominatim.NewNominatim("", []string{"de", "en"}, testMatcherConfig, norma, api, "test"),
	}
	if config.Webserver.UseJWT {
		s.engine.GET("/api/v1/check", s.CheckJwt(), s.checkHandler)
	} else {
		s.engine.GET("/api/v1/check", s.checkHandler)
	}
	return s
}

func doCheck(t *testing.T, s *Service, query url.Values, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/check?"+query.Encode(), nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	s.engine.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("invalid JSON response %q: %v", rec.Body.String(), err)
	}
	return v
}

func withQuery(base url.Values, key, value string) url.Values {
	q := url.Values{}
	for k, v := range base {
		q[k] = append([]string(nil), v...)
	}
	q.Set(key, value)
	return q
}

func allMatched(s types.SourceOfTruth) bool {
	return s.StreetMatched && s.CityMatched && s.PostalCodeMatched && s.CityToPostalCodeMatched && s.CountryCodeMatched
}

func TestCheckHandlerInputLimits(t *testing.T) {
	s := newTestService(t, ServiceConfig{}, fakeNominatimAPI{results: nominatimMatch})

	tests := []struct {
		name      string
		key       string
		value     string
		wantError string
	}{
		{name: "street too long", key: "street", value: strings.Repeat("a", 501), wantError: "street field exceed length limit of 500 elements"},
		{name: "city too long", key: "city", value: strings.Repeat("a", 101), wantError: "city field exceed length limit of 100 elements"},
		{name: "postal code too long", key: "postal_code", value: strings.Repeat("1", 51), wantError: "postal code field exceed length limit of 50 elements"},
		{name: "country code too long", key: "country_code", value: "deu", wantError: "country code field exceed length limit of 2 elements"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := doCheck(t, s, withQuery(matchingQuery, test.key, test.value), nil)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
			if got := decode[map[string]string](t, rec)["error"]; got != test.wantError {
				t.Errorf("error = %q, want %q", got, test.wantError)
			}
		})
	}
}

func TestCheckHandlerInputAtLimitIsAccepted(t *testing.T) {
	s := newTestService(t, ServiceConfig{}, fakeNominatimAPI{})

	query := url.Values{
		"street":       {strings.Repeat("a", 500)},
		"city":         {strings.Repeat("a", 100)},
		"postal_code":  {strings.Repeat("1", 50)},
		"country_code": {"de"},
	}
	if rec := doCheck(t, s, query, nil); rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestCheckHandlerNominatimMatch(t *testing.T) {
	s := newTestService(t, ServiceConfig{Version: "1.2.3"}, fakeNominatimAPI{results: nominatimMatch})

	rec := doCheck(t, s, matchingQuery, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	res := decode[types.Result](t, rec)
	if !allMatched(res.SourceOfTruth) {
		t.Errorf("source of truth = %+v, want everything matched", res.SourceOfTruth)
	}
	if res.Version != "1.2.3" {
		t.Errorf("version = %q, want %q", res.Version, "1.2.3")
	}
	if res.Street != "StreetOne PartTwo" || res.City != "CityOne" || res.PostalCode != "12345" {
		t.Errorf("input not echoed: %+v", res.Input)
	}
	if res.CountryCode != "de" {
		t.Errorf("country code = %q, want lower case %q", res.CountryCode, "de")
	}
	if strings.Contains(rec.Body.String(), `"details"`) {
		t.Errorf("response contains debug details without debug_details=true: %s", rec.Body.String())
	}
}

func TestCheckHandlerNominatimNoMatch(t *testing.T) {
	s := newTestService(t, ServiceConfig{}, fakeNominatimAPI{})

	rec := doCheck(t, s, matchingQuery, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	res := decode[types.Result](t, rec)
	if res.SourceOfTruth != (types.SourceOfTruth{}) {
		t.Errorf("source of truth = %+v, want nothing matched", res.SourceOfTruth)
	}
}

func TestCheckHandlerDebugDetails(t *testing.T) {
	s := newTestService(t, ServiceConfig{}, fakeNominatimAPI{results: nominatimMatch})

	tests := []struct {
		value       string
		wantDetails bool
	}{
		{value: "true", wantDetails: true},
		{value: "false", wantDetails: false},
		{value: "yes", wantDetails: false},
		{value: "TRUE", wantDetails: false},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			rec := doCheck(t, s, withQuery(matchingQuery, "debug_details", test.value), nil)

			body := decode[map[string]any](t, rec)
			details, ok := body["details"].(map[string]any)
			if ok != test.wantDetails {
				t.Fatalf("details present = %v, want %v (body %s)", ok, test.wantDetails, rec.Body.String())
			}
			if !ok {
				return
			}
			for _, key := range []string{"city_street_matches", "postal_code_street_matches", "city_postal_code_matches"} {
				if list, _ := details[key].([]any); len(list) == 0 {
					t.Errorf("details[%q] is empty, want matches", key)
				}
			}
		})
	}
}

func TestCheckHandlerNominatimError(t *testing.T) {
	s := newTestService(t, ServiceConfig{}, fakeNominatimAPI{err: errors.New("first line\nsecond line")})

	rec := doCheck(t, s, matchingQuery, nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	body := decode[map[string][]string](t, rec)
	// errors of the parallel Nominatim requests are joined, each line is one element
	msg := body["NominatimError"]
	if !slices.Contains(msg, "first line") || !slices.Contains(msg, "second line") {
		t.Errorf("NominatimError = %q, want the error split by lines", msg)
	}
	for _, line := range msg {
		if strings.Contains(line, "\n") {
			t.Errorf("NominatimError element %q contains a line break", line)
		}
	}
}

func TestCheckHandlerUnknownCountryUsesFallbackNormalizer(t *testing.T) {
	s := newTestService(t, ServiceConfig{}, fakeNominatimAPI{})

	rec := doCheck(t, s, withQuery(matchingQuery, "country_code", "xx"), nil)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}

// --- JWT -------------------------------------------------------------------

var jwtKey = []byte("extremelysecret")

func signToken(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestCheckJwt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Service{config: &ServiceConfig{Webserver: WebserverConfig{JwtSigningKey: jwtKey, UseJWT: true}}}

	engine := gin.New()
	engine.GET("/protected", s.CheckJwt(), func(ctx *gin.Context) {
		subject, _ := ctx.Get("SubjectFromToken")
		ctx.JSON(http.StatusOK, gin.H{"subject": subject})
	})

	future := time.Now().Add(time.Hour).Unix()
	past := time.Now().Add(-time.Hour).Unix()

	noneToken := signToken(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.MapClaims{"sub": "tester"})

	tests := []struct {
		name        string
		header      string
		wantStatus  int
		wantMessage string
		wantSubject string
	}{
		{name: "valid token", header: "Bearer " + signToken(t, jwt.SigningMethodHS256, jwtKey, jwt.MapClaims{"sub": "tester", "exp": future}), wantStatus: http.StatusOK, wantSubject: "tester"},
		{name: "valid token without bearer prefix", header: signToken(t, jwt.SigningMethodHS256, jwtKey, jwt.MapClaims{"sub": "tester"}), wantStatus: http.StatusOK, wantSubject: "tester"},
		{name: "valid token with HS512", header: "Bearer " + signToken(t, jwt.SigningMethodHS512, jwtKey, jwt.MapClaims{"sub": "other"}), wantStatus: http.StatusOK, wantSubject: "other"},
		{name: "no token", header: "", wantStatus: http.StatusUnauthorized, wantMessage: "No token provided"},
		{name: "malformed token", header: "Bearer not.a.token", wantStatus: http.StatusBadRequest, wantMessage: "Invalid token"},
		{name: "wrong signing key", header: "Bearer " + signToken(t, jwt.SigningMethodHS256, []byte("wrong"), jwt.MapClaims{"sub": "tester"}), wantStatus: http.StatusUnauthorized, wantMessage: "Invalid token signature"},
		{name: "expired token", header: "Bearer " + signToken(t, jwt.SigningMethodHS256, jwtKey, jwt.MapClaims{"sub": "tester", "exp": past}), wantStatus: http.StatusUnauthorized, wantMessage: "Token expired"},
		{name: "token not valid yet", header: "Bearer " + signToken(t, jwt.SigningMethodHS256, jwtKey, jwt.MapClaims{"sub": "tester", "nbf": future}), wantStatus: http.StatusUnauthorized, wantMessage: "Token expired"},
		{name: "alg none is rejected", header: "Bearer " + noneToken, wantStatus: http.StatusInternalServerError, wantMessage: "Could not parse token"},
		{name: "subject is not a string", header: "Bearer " + signToken(t, jwt.SigningMethodHS256, jwtKey, jwt.MapClaims{"sub": 42}), wantStatus: http.StatusBadRequest, wantMessage: "Invalid token"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if test.header != "" {
				req.Header.Set("Authorization", test.header)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)

			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, test.wantStatus, rec.Body.String())
			}
			body := decode[map[string]any](t, rec)
			if test.wantStatus == http.StatusOK {
				if body["subject"] != test.wantSubject {
					t.Errorf("subject = %v, want %q", body["subject"], test.wantSubject)
				}
				return
			}
			if body["message"] != test.wantMessage {
				t.Errorf("message = %v, want %q", body["message"], test.wantMessage)
			}
			if _, called := body["subject"]; called {
				t.Error("protected handler was called for a rejected token")
			}
		})
	}
}

// metricValue returns the value of a counter or gauge for the given "user" label.
func metricValue(t *testing.T, collector prometheus.Collector, user string) float64 {
	t.Helper()
	reg := prometheus.NewRegistry()
	reg.MustRegister(collector)
	families, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			for _, label := range metric.GetLabel() {
				if label.GetName() == "user" && label.GetValue() == user {
					return metric.GetCounter().GetValue() + metric.GetGauge().GetValue()
				}
			}
		}
	}
	t.Fatalf("no metric for user %q", user)
	return 0
}

func TestCheckHandlerWithJwtCountsRequests(t *testing.T) {
	s := newTestService(t, ServiceConfig{Webserver: WebserverConfig{JwtSigningKey: jwtKey, UseJWT: true}}, fakeNominatimAPI{results: nominatimMatch})

	subject := fmt.Sprintf("tester-%d", time.Now().UnixNano())
	header := http.Header{"Authorization": {"Bearer " + signToken(t, jwt.SigningMethodHS256, jwtKey, jwt.MapClaims{"sub": subject})}}

	for range 2 {
		if rec := doCheck(t, s, matchingQuery, header); rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
	}

	if got := metricValue(t, allRequests, subject); got != 2 {
		t.Errorf("processed requests for %q = %v, want 2", subject, got)
	}
	if got := metricValue(t, activeRequest, subject); got != 0 {
		t.Errorf("active requests for %q = %v, want 0 after the requests finished", subject, got)
	}

	if rec := doCheck(t, s, matchingQuery, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("status without token = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// --- list matcher (ClickHouse) path ----------------------------------------

// fakeCountryMatcher answers all three list checks with fixed results.
type fakeCountryMatcher struct {
	countryCode string
	result      types.PairMatching
}

func (f fakeCountryMatcher) send(r types.PairMatching) chan types.PairMatching {
	c := make(chan types.PairMatching, 1)
	c <- r
	return c
}

func (f fakeCountryMatcher) CityStreetCheck(types.NormalizeInput) chan types.PairMatching {
	return f.send(types.PairMatching{StreetCityMatch: f.result.StreetCityMatch, StreetCityMatches: f.result.StreetCityMatches})
}

func (f fakeCountryMatcher) PostalCodeStreetCheck(types.NormalizeInput) chan types.PairMatching {
	return f.send(types.PairMatching{PostalCodeStreetMatch: f.result.PostalCodeStreetMatch, PostalCodeStreetMatches: f.result.PostalCodeStreetMatches})
}

func (f fakeCountryMatcher) PostalCodeCityCheck(types.NormalizeInput) chan types.PairMatching {
	return f.send(types.PairMatching{CityPostalCodeMatch: f.result.CityPostalCodeMatch, CityPostalCodeMatches: f.result.CityPostalCodeMatches})
}

func (f fakeCountryMatcher) GetCountryCode() string {
	return f.countryCode
}

var listMatcherConfig = algorithms.MatchSeverityConfig{Algorithm: edlib.DamerauLevenshtein, AlgorithmThreshold: 0.74}

func newListMatcherService(t *testing.T, list types.PairMatching, api fakeNominatimAPI) *Service {
	t.Helper()
	s := newTestService(t, ServiceConfig{ClickhouseEnabled: true}, api)
	lm := listmatcher.NewMatcher(listMatcherConfig)
	lm.RegisterChecker(fakeCountryMatcher{countryCode: "de", result: list})
	s.listMatcher = lm
	return s
}

var fullListMatch = types.PairMatching{
	StreetCityMatch:         true,
	StreetCityMatches:       []types.CityStreetPostalCode{{City: "cityone", Street: "streetone parttwo", CountryCode: "de", WasListMatch: true}},
	PostalCodeStreetMatch:   true,
	PostalCodeStreetMatches: []types.PostalCodeStreet{{PostalCode: "12345", Street: "streetone parttwo", CountryCode: "de", WasListMatch: true}},
	CityPostalCodeMatch:     true,
	CityPostalCodeMatches:   []types.CityPostalCode{{City: "cityone", PostalCode: "12345", CountryCode: "de", WasListMatch: true}},
}

func TestCheckHandlerListMatcherFullMatch(t *testing.T) {
	// Nominatim finds nothing, the list matcher everything
	s := newListMatcherService(t, fullListMatch, fakeNominatimAPI{})

	rec := doCheck(t, s, withQuery(matchingQuery, "debug_details", "true"), nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	res := decode[types.DebugResult](t, rec)
	if !allMatched(res.SourceOfTruth) {
		t.Errorf("source of truth = %+v, want everything matched", res.SourceOfTruth)
	}
	if len(res.StreetCityMatches) != 1 || !res.StreetCityMatches[0].WasListMatch {
		t.Errorf("city/street matches = %+v, want the list match", res.StreetCityMatches)
	}
	if res.MatchSeverityConfig.AlgorithmThreshold != listMatcherConfig.AlgorithmThreshold {
		t.Errorf("parameters = %+v, want the list matcher config", res.MatchSeverityConfig)
	}
}

func TestCheckHandlerListMatcherNominatimFullMatch(t *testing.T) {
	// the list matcher finds nothing, Nominatim everything
	s := newListMatcherService(t, types.PairMatching{}, fakeNominatimAPI{results: nominatimMatch})

	rec := doCheck(t, s, matchingQuery, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if res := decode[types.Result](t, rec); !allMatched(res.SourceOfTruth) {
		t.Errorf("source of truth = %+v, want everything matched", res.SourceOfTruth)
	}
}

func TestCheckHandlerListMatcherCombinesPartialResults(t *testing.T) {
	// the list matcher only knows city and postal code, Nominatim nothing
	list := types.PairMatching{
		CityPostalCodeMatch:   true,
		CityPostalCodeMatches: fullListMatch.CityPostalCodeMatches,
	}
	s := newListMatcherService(t, list, fakeNominatimAPI{})

	rec := doCheck(t, s, withQuery(matchingQuery, "debug_details", "true"), nil)

	res := decode[types.DebugResult](t, rec)
	want := types.SourceOfTruth{
		CityMatched:             true,
		PostalCodeMatched:       true,
		CityToPostalCodeMatched: true,
		CountryCodeMatched:      true,
	}
	if res.SourceOfTruth != want {
		t.Errorf("source of truth = %+v, want %+v", res.SourceOfTruth, want)
	}
	if len(res.PostalCodeCityMatches) != 1 {
		t.Errorf("city/postal code matches = %+v, want the list match", res.PostalCodeCityMatches)
	}
}

func TestCheckHandlerListMatcherNominatimError(t *testing.T) {
	s := newListMatcherService(t, types.PairMatching{}, fakeNominatimAPI{err: errors.New("nominatim down")})

	rec := doCheck(t, s, matchingQuery, nil)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d (body %s)", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
}

func TestCheckHandlerListMatcherNotUsedForOtherCountries(t *testing.T) {
	// a full list match for "de" must not be used for an "at" address
	s := newListMatcherService(t, fullListMatch, fakeNominatimAPI{})

	rec := doCheck(t, s, withQuery(matchingQuery, "country_code", "at"), nil)

	if res := decode[types.Result](t, rec); res.SourceOfTruth != (types.SourceOfTruth{}) {
		t.Errorf("source of truth = %+v, want nothing matched", res.SourceOfTruth)
	}
}

// --- cache -----------------------------------------------------------------

// fakeMemcached implements the small part of the memcached text protocol used
// by gomemcache (get/gets, add, set).
type fakeMemcached struct {
	listener net.Listener
	mu       sync.Mutex
	items    map[string][]byte
}

func startFakeMemcached(t *testing.T) *fakeMemcached {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot listen on a local port: %v", err)
	}
	m := &fakeMemcached{listener: l, items: map[string][]byte{}}
	t.Cleanup(func() {
		// closing only stops the accept loop, an error here does not affect the test
		_ = l.Close()
	})
	go m.serve()
	return m
}

func (m *fakeMemcached) addr() string {
	return m.listener.Addr().String()
}

func (m *fakeMemcached) set(key string, value []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[key] = value
}

func (m *fakeMemcached) len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.items)
}

func (m *fakeMemcached) serve() {
	for {
		conn, err := m.listener.Accept()
		if err != nil {
			return
		}
		go m.handle(conn)
	}
}

func (m *fakeMemcached) handle(conn net.Conn) {
	defer func(conn net.Conn) {
		_ = conn.Close()
	}(conn)
	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	for {
		line, err := rw.ReadString('\n')
		if err != nil {
			return
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		var response string
		switch fields[0] {
		case "get", "gets":
			m.mu.Lock()
			for _, key := range fields[1:] {
				if value, ok := m.items[key]; ok {
					response += fmt.Sprintf("VALUE %s 0 %d 1\r\n%s\r\n", key, len(value), value)
				}
			}
			m.mu.Unlock()
			response += "END\r\n"
		case "add", "set":
			if len(fields) < 5 {
				response = "ERROR\r\n"
				break
			}
			size, err := strconv.Atoi(fields[4])
			if err != nil {
				response = "ERROR\r\n"
				break
			}
			data := make([]byte, size+2)
			if _, err := io.ReadFull(rw.Reader, data); err != nil {
				return
			}
			m.mu.Lock()
			_, exists := m.items[fields[1]]
			if fields[0] == "add" && exists {
				response = "NOT_STORED\r\n"
			} else {
				m.items[fields[1]] = data[:size]
				response = "STORED\r\n"
			}
			m.mu.Unlock()
		default:
			response = "ERROR\r\n"
		}

		// the client closed the connection: stop serving it
		if _, err := rw.WriteString(response); err != nil {
			return
		}
		if err := rw.Flush(); err != nil {
			return
		}
	}
}

func newCachedService(t *testing.T, cacheAddr string, api fakeNominatimAPI) *Service {
	t.Helper()
	s := newTestService(t, ServiceConfig{UseCaching: true, CacheUrl: cacheAddr}, api)
	s.mc = memcache.New(cacheAddr)
	return s
}

func TestCheckHandlerCachesResult(t *testing.T) {
	mc := startFakeMemcached(t)
	calls := &atomic.Int32{}
	s := newCachedService(t, mc.addr(), fakeNominatimAPI{results: nominatimMatch, calls: calls})

	first := doCheck(t, s, matchingQuery, nil)
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d (body %s)", first.Code, first.Body.String())
	}
	if mc.len() != 1 {
		t.Fatalf("cache has %d items after the first request, want 1", mc.len())
	}
	callsAfterFirst := calls.Load()
	if callsAfterFirst == 0 {
		t.Fatal("Nominatim was not called for the first request")
	}

	second := doCheck(t, s, matchingQuery, nil)
	if second.Code != http.StatusOK {
		t.Fatalf("second status = %d (body %s)", second.Code, second.Body.String())
	}
	if calls.Load() != callsAfterFirst {
		t.Errorf("Nominatim called %d more times for a cached request", calls.Load()-callsAfterFirst)
	}
	if !allMatched(decode[types.Result](t, second).SourceOfTruth) {
		t.Errorf("cached result = %s, want everything matched", second.Body.String())
	}
	if strings.Contains(second.Body.String(), `"details"`) {
		t.Error("cached response contains debug details without debug_details=true")
	}
}

func TestCheckHandlerCacheHitWithDebugDetails(t *testing.T) {
	mc := startFakeMemcached(t)
	s := newCachedService(t, mc.addr(), fakeNominatimAPI{results: nominatimMatch})

	doCheck(t, s, matchingQuery, nil)

	// same address in a different spelling hits the same cache entry
	query := withQuery(matchingQuery, "street", "STREETONE PARTTWO")
	query.Set("debug_details", "true")
	rec := doCheck(t, s, query, nil)

	res := decode[types.DebugResult](t, rec)
	if res.Street != "STREETONE PARTTWO" {
		t.Errorf("street = %q, want the input of this request", res.Street)
	}
	if len(res.StreetCityMatches) == 0 {
		t.Errorf("debug details from cache are empty: %s", rec.Body.String())
	}
}

func TestCheckHandlerCacheUnavailable(t *testing.T) {
	// nothing listens on this address: the request must still be answered
	s := newCachedService(t, "127.0.0.1:1", fakeNominatimAPI{results: nominatimMatch})
	s.mc.Timeout = 200 * time.Millisecond

	rec := doCheck(t, s, matchingQuery, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !allMatched(decode[types.Result](t, rec).SourceOfTruth) {
		t.Errorf("result = %s, want everything matched", rec.Body.String())
	}
}

func TestCheckCacheInvalidJSON(t *testing.T) {
	mc := startFakeMemcached(t)
	s := newCachedService(t, mc.addr(), fakeNominatimAPI{})

	input := types.Input{Street: "a street", City: "a city", PostalCode: "12345", CountryCode: "de", Normalizer: s.normalizer.Get("de")}
	mc.set(s.createHash(input), []byte("{not json"))

	if _, err := s.checkCache(input); err == nil {
		t.Error("checkCache() error = nil, want JSON error")
	}
}

func TestCreateHash(t *testing.T) {
	norma := normalization.NewNormalizer("generic")
	s := &Service{config: &ServiceConfig{Version: "1"}}
	input := types.Input{Street: "Hauptstraße 1", City: "Berlin", PostalCode: "10115", CountryCode: "de", Normalizer: norma.Get("de")}

	base := s.createHash(input)
	if len(base) != 40 {
		t.Errorf("hash %q has length %d, want 40 (hex SHA-1)", base, len(base))
	}

	sameNormalized := input
	sameNormalized.Street = "HAUPTSTRASSE 1"
	sameNormalized.City = "  berlin "
	if got := s.createHash(sameNormalized); got != base {
		t.Errorf("hash differs for input that normalizes to the same value: %q vs %q", got, base)
	}

	otherCity := input
	otherCity.City = "Hamburg"
	if s.createHash(otherCity) == base {
		t.Error("hash is equal for a different city")
	}

	otherVersion := &Service{config: &ServiceConfig{Version: "2"}}
	if otherVersion.createHash(input) == base {
		t.Error("hash is equal for a different version")
	}
}
