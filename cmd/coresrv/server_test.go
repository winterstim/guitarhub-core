package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(newMux(slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)
	return srv
}

func post(t *testing.T, url, body string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close response: %v", err)
		}
	}()
	out, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, out
}

func TestValidate(t *testing.T) {
	srv := newTestServer(t)
	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"legal square", `{"body":"st","points":[[-60,-20],[-2,-20],[-2,20],[-60,20]]}`, http.StatusOK, ""},
		{"dent across a knob", `{"body":"st","points":[[-60,-20],[-2,-20],[-2,20],[-33,9],[-60,20]]}`, http.StatusUnprocessableEntity, "outline_enters_hardware"},
		{"bow tie", `{"body":"st","points":[[-60,-20],[-2,20],[-2,-20],[-60,20]]}`, http.StatusUnprocessableEntity, "outline_self_intersects"},
		{"unknown field", `{"body":"st","points":[],"extra":1}`, http.StatusBadRequest, "bad_json"},
		{"not JSON", `points`, http.StatusBadRequest, "bad_json"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, body := post(t, srv.URL+"/validate", tc.body)
			if status != tc.status {
				t.Fatalf("status %d, want %d: %s", status, tc.status, body)
			}
			if tc.code == "" {
				return
			}
			var e apiError
			if err := json.Unmarshal(body, &e); err != nil || e.Code != tc.code {
				t.Fatalf("error %s, want code %s", body, tc.code)
			}
		})
	}
}

func TestPlansFromDocument(t *testing.T) {
	srv := newTestServer(t)
	doc, err := os.ReadFile("../../plans/testdata/guitarhub-sample-doc.json")
	if err != nil {
		t.Fatal(err)
	}
	for format, magic := range map[string]string{"pdf": "%PDF", "dxf": "0\nSECTION", "svg": "<svg", "bom": "#"} {
		t.Run(format, func(t *testing.T) {
			status, body := post(t, srv.URL+"/plans/"+format, string(doc))
			if status != http.StatusOK {
				t.Fatalf("status %d: %s", status, body)
			}
			if !bytes.Contains(body[:min(len(body), 200)], []byte(magic)) {
				t.Fatalf("%s output does not start like one: %q", format, body[:min(len(body), 40)])
			}
		})
	}
	status, _ := post(t, srv.URL+"/plans/zip", string(doc))
	if status != http.StatusNotFound {
		t.Fatalf("unknown format answered %d", status)
	}
}

func TestRequestBodyLimit(t *testing.T) {
	srv := newTestServer(t)
	status, _ := post(t, srv.URL+"/plans/pdf", strings.Repeat(" ", maxBody+1))
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body answered %d", status)
	}
}

func TestCatalogueIsDemoData(t *testing.T) {
	srv := newTestServer(t)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/catalogue", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close response: %v", err)
		}
	}()
	var c struct {
		Bodies []struct {
			ID   string `json:"id"`
			Demo bool   `json:"demo"`
		} `json:"bodies"`
	}
	if err := json.NewDecoder(res.Body).Decode(&c); err != nil {
		t.Fatal(err)
	}
	if len(c.Bodies) == 0 {
		t.Fatal("empty catalogue")
	}
	for _, b := range c.Bodies {
		if !b.Demo {
			t.Errorf("%s is not marked as demo data", b.ID)
		}
	}
}
