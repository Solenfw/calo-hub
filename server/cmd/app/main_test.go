package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoggingMiddlewareSkipsHealthyHealthChecks(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(nil) })

	status := http.StatusOK
	handler := loggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}))

	tests := []struct {
		path    string
		status  int
		wantLog bool
	}{
		{path: "/healthz", status: http.StatusOK, wantLog: false},
		{path: "/healthz", status: http.StatusServiceUnavailable, wantLog: true},
		{path: "/report", status: http.StatusOK, wantLog: true},
	}

	for _, tt := range tests {
		buf.Reset()
		status = tt.status
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tt.path, nil))

		logged := strings.Contains(buf.String(), tt.path)
		if logged != tt.wantLog {
			t.Errorf("GET %s -> %d: logged = %v, want %v (log: %q)", tt.path, tt.status, logged, tt.wantLog, buf.String())
		}
	}
}
