// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileServer_Embedded_ServesIndex(t *testing.T) {
	handler := FileServer("")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	// internal/web/dist/ contains either the placeholder stub tracked in
	// git or the real SvelteKit bundle produced by `mise run web:embed`. Both
	// are valid HTML documents, so assert on the HTML shape rather than
	// bundle-specific markers that only exist after a build.
	assert.Contains(t, rec.Body.String(), "<!doctype html>")
}

func TestFileServer_Embedded_SPAFallback(t *testing.T) {
	handler := FileServer("")
	req := httptest.NewRequest(http.MethodGet, "/some/client/route", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	// SPA fallback serves index.html for client-side routes; see the
	// ServesIndex test for why we assert on the HTML shape.
	assert.Contains(t, rec.Body.String(), "<!doctype html>")
}

func TestFileServerServesIndexFromTheOverrideDirectory(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, writeTestFile(dir, "index.html", "<h1>Custom Build</h1>"))
	handler := FileServer(dir)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Custom Build")
}

func TestFileServer_Override_SPAFallback(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, writeTestFile(dir, "index.html", "<h1>Custom SPA</h1>"))
	handler := FileServer(dir)
	req := httptest.NewRequest(http.MethodGet, "/nonexistent/route", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Custom SPA")
}

func TestFileServerReturns404ForAnAssetThatDoesNotExist(t *testing.T) {
	handler := FileServer("")
	req := httptest.NewRequest(http.MethodGet, "/missing.js", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func writeTestFile(dir, name, content string) error {
	return os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600)
}
