package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/shyun-cc/shw-gf-lib/tracex"
)

func TestStructuredRuntimeLogs(t *testing.T) {
	ctx := setupLogging(context.Background())
	processID := tracex.FromCtx(ctx)
	if processID == "" {
		t.Fatal("runtime context is missing a trace ID")
	}
	logs := captureLogs(t)
	requestCtx := tracex.New(ctx)
	glog.Infof(requestCtx, "first line\nsecond line")
	glog.Info(context.Background(), "framework")
	log.Print("stdlib")

	for _, want := range []struct{ id, message string }{
		{tracex.FromCtx(requestCtx), "first line\nsecond line"},
		{processID, "framework"},
		{processID, "stdlib"},
	} {
		var entry struct{ ID, MG string }
		if err := json.Unmarshal(nextLogLine(t, logs), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.ID != want.id || entry.MG != want.message {
			t.Fatalf("log = %+v, want %+v", entry, want)
		}
	}
	if logs.Len() != 0 {
		t.Fatalf("unexpected log output: %s", logs)
	}
}

func TestAPIErrorTrace(t *testing.T) {
	setupLogging(context.Background())
	logs := captureLogs(t)
	server := ghttp.GetServer(t.Name() + "-" + tracex.FromCtx(tracex.New(context.Background())))
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.SetGraceful(false)
	api{}.bind(server)
	server.BindHandler("GET:/api/v1/test-failure", func(r *ghttp.Request) {
		panic("sensitive panic detail")
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	for _, tc := range []struct {
		path    string
		status  int
		message string
	}{
		{"/api/v1/lots", http.StatusUnauthorized, "valid bearer credential required"},
		{"/api/v1/missing", http.StatusNotFound, "not found"},
		{"/api/v1/test-failure", http.StatusInternalServerError, "internal server error"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			upstream := tracex.New(context.Background())
			request := httptest.NewRequest(http.MethodGet, tc.path, nil).WithContext(upstream)
			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, request)

			var body struct{ Error, TraceID string }
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid error response %q: %v", recorder.Body.String(), err)
			}
			var entry struct{ ID, MG string }
			line := nextLogLine(t, logs)
			if err := json.Unmarshal(line, &entry); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != tc.status || body.Error != tc.message || entry.MG != tc.message {
				t.Fatalf("status = %d, response = %+v, log = %+v", recorder.Code, body, entry)
			}
			if body.TraceID != tracex.FromCtx(upstream) || body.TraceID != entry.ID || body.TraceID != recorder.Header().Get("Trace-ID") {
				t.Fatalf("trace mismatch between upstream, response and log: %+v, %+v", body, entry)
			}
			if strings.Contains(string(line), "sensitive panic detail") || logs.Len() != 0 {
				t.Fatalf("unexpected log output: %s%s", line, logs)
			}
		})
	}
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	original := glog.GetWriter()
	glog.SetWriter(&logs)
	t.Cleanup(func() { glog.SetWriter(original) })
	return &logs
}

func nextLogLine(t *testing.T, logs *bytes.Buffer) []byte {
	t.Helper()
	line, err := logs.ReadBytes('\n')
	if err != nil {
		t.Fatalf("missing complete JSON log line: %q: %v", line, err)
	}
	return line
}
