package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScanDecodesReport(t *testing.T) {
	const body = `{
		"target":"https://example.com/","profile":"saas-api","score":88,"grade":"B",
		"pages_scanned":3,
		"layers":[{"layer":"discovery","score":91,"weight":0.45}],
		"checks":[
			{"id":"llms","title":"llms.txt present","layer":"discovery","weight":3,"score":1},
			{"id":"sm","title":"sitemap.xml present","layer":"discovery","weight":2,"score":0,
			 "findings":[{"severity":"warn","message":"no sitemap"}],"remedy":"add a sitemap"}
		],
		"skipped":["openapi"]
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/scan" {
			t.Errorf("path = %q, want /v1/scan", r.URL.Path)
		}
		if got := r.URL.Query().Get("url"); got != "example.com" {
			t.Errorf("url param = %q, want example.com", got)
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	t.Setenv("CRWL_API_BASE", srv.URL)

	r, err := scan(context.Background(), "example.com", 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.Score != 88 || r.Grade != "B" || r.Profile != "saas-api" {
		t.Errorf("got score=%d grade=%s profile=%s", r.Score, r.Grade, r.Profile)
	}
	if len(r.Checks) != 2 || r.Checks[1].Remedy != "add a sitemap" {
		t.Errorf("checks not decoded: %+v", r.Checks)
	}
	if len(r.Skipped) != 1 || r.Skipped[0] != "openapi" {
		t.Errorf("skipped not decoded: %+v", r.Skipped)
	}
}

func TestFixDecodesFiles(t *testing.T) {
	const body = `{"report":{"target":"https://example.com/","score":50,"grade":"F"},
		"fixes":[{"path":"llms.txt","contents":"# Example\n","note":"edit me"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	t.Setenv("CRWL_API_BASE", srv.URL)

	rep, files, err := fixFiles(context.Background(), "example.com", 1)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Grade != "F" {
		t.Errorf("grade = %q, want F", rep.Grade)
	}
	if len(files) != 1 || files[0].Path != "llms.txt" || !strings.Contains(files[0].Contents, "# Example") {
		t.Errorf("files not decoded: %+v", files)
	}
}

func TestAPIErrorIsSurfaced(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"scan failed"}`))
	}))
	defer srv.Close()
	t.Setenv("CRWL_API_BASE", srv.URL)

	if _, err := scan(context.Background(), "example.com", 0); err == nil || !strings.Contains(err.Error(), "scan failed") {
		t.Errorf("expected surfaced API error, got %v", err)
	}
}
