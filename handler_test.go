package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestApp() *echo.Echo {
	e := echo.New()
	e.GET("/api/v1/feature_flags", getFeatureFlags)
	e.GET(featureFlagRoute, getFeatureFlag)
	e.POST(featureFlagRoute, CreateFeatureFlag)
	e.PUT(featureFlagRoute, UpdateFeatureFlag)
	e.DELETE(featureFlagRoute, deleteFeatureFlag)
	e.GET("/api/v1/health", getHealth)
	return e
}

func dispatch(e *echo.Echo, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestGetHealth(t *testing.T) {
	f := newFakeStore()
	store = f
	rec := dispatch(newTestApp(), http.MethodGet, "/api/v1/health", "")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Healthy", rec.Body.String())
}

func TestGetFeatureFlag(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		seed       map[string]string
		wantStatus int
		wantBody   string
	}{
		{name: "missing key returns 404 with error message", key: "missing", wantStatus: http.StatusNotFound, wantBody: "Key not found"},
		{name: "existing key returns its value", key: "flag1", seed: map[string]string{"flag1": "enabled"}, wantStatus: http.StatusOK, wantBody: "enabled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			store = f
			rec := dispatch(newTestApp(), http.MethodGet, "/api/v1/feature_flags/"+tt.key, "")
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())
		})
	}
}

func TestGetFeatureFlags(t *testing.T) {
	tests := []struct {
		name       string
		seed       map[string]string
		wantStatus int
		wantContains []string
	}{
		{name: "empty list returns empty JSON array", seed: nil, wantStatus: http.StatusOK, wantContains: []string{}},
		{name: "list with flags returns array of keys", seed: map[string]string{"a": "1", "b": "2"}, wantStatus: http.StatusOK, wantContains: []string{"a", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			store = f
			rec := dispatch(newTestApp(), http.MethodGet, "/api/v1/feature_flags", "")
			assert.Equal(t, tt.wantStatus, rec.Code)
			for _, key := range tt.wantContains {
				assert.Contains(t, rec.Body.String(), key)
			}
		})
	}
}

func TestCreateFeatureFlag(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		body         string
		seed         map[string]string
		wantStatus   int
		wantBody     string
		wantStored   string // expected value in store after request
	}{
		{name: "creates new flag from request body", key: "new-flag", body: "enabled", wantStatus: http.StatusAccepted, wantBody: "", wantStored: "enabled"},
		{name: "existing flag returns conflict", key: "existing", seed: map[string]string{"existing": "old"}, body: "v2", wantStatus: http.StatusConflict, wantBody: "Feature flag found", wantStored: "old"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			store = f
			rec := dispatch(newTestApp(), http.MethodPost, "/api/v1/feature_flags/"+tt.key, tt.body)
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())
			if tt.wantStored != "" {
				val, err := f.Get(tt.key)
				require.NoError(t, err)
				assert.Equal(t, tt.wantStored, val)
			}
		})
	}
}

func TestUpdateFeatureFlag(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		body       string
		seed       map[string]string
		wantStatus int
		wantBody   string
		wantStored string
	}{
		{name: "missing key returns conflict", key: "missing", body: "v", wantStatus: http.StatusConflict, wantBody: "Feature flag not found", wantStored: ""},
		{name: "updates existing flag", key: "existing", seed: map[string]string{"existing": "old"}, body: "updated", wantStatus: http.StatusAccepted, wantBody: "", wantStored: "updated"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			store = f
			rec := dispatch(newTestApp(), http.MethodPut, "/api/v1/feature_flags/"+tt.key, tt.body)
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())
			if tt.wantStored != "" {
				val, err := f.Get(tt.key)
				require.NoError(t, err)
				assert.Equal(t, tt.wantStored, val)
			}
		})
	}
}

func TestDeleteFeatureFlag(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		seed       map[string]string
		wantStatus int
		wantBody   string
		wantMissing bool
	}{
		{name: "deletes existing flag", key: "flag", seed: map[string]string{"flag": "v"}, wantStatus: http.StatusOK, wantBody: "", wantMissing: true},
		{name: "deleting missing flag is a no-op", key: "missing", wantStatus: http.StatusOK, wantBody: "", wantMissing: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeStore()
			for k, v := range tt.seed {
				require.NoError(t, f.Set(k, v))
			}
			store = f
			rec := dispatch(newTestApp(), http.MethodDelete, "/api/v1/feature_flags/"+tt.key, "")
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantBody, rec.Body.String())
			if tt.wantMissing {
				_, err := f.Get(tt.key)
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrKeyNotFound)
			}
		})
	}
}

func TestRequestBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "reads full request body", body: "request body content", want: "request body content"},
		{name: "empty body returns empty string", body: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/feature_flags/x", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			got, err := RequestBody(c)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}