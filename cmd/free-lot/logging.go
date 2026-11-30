package main

import (
	"context"
	"log"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/shyun-cc/shw-gf-lib/logging"
	"github.com/shyun-cc/shw-gf-lib/tracex"
)

var initLogging = sync.OnceValue(func() string {
	ctx, id := tracex.Ensure(context.Background())
	logging.Setup()
	formatJSON := glog.GetDefaultHandler()
	glog.SetDefaultHandler(func(ctx context.Context, in *glog.HandlerInput) {
		// The public formatter omits id if GoFrame logs without a trace.
		if in.TraceId == "" {
			in.TraceId = id
		}
		formatJSON(ctx, in)
	})

	// Goose and other stdlib log callers share the runtime formatter.
	log.SetFlags(0)
	log.SetOutput(standardLogWriter{ctx: ctx})
	return id
})

func setupLogging(ctx context.Context) context.Context {
	id := initLogging()
	if tracex.FromCtx(ctx) == "" {
		ctx, _ = tracex.WithTraceID(ctx, id)
	}
	return ctx
}

type standardLogWriter struct {
	ctx context.Context
}

func (w standardLogWriter) Write(p []byte) (int, error) {
	glog.Infof(w.ctx, "%s", strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}
