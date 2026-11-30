package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shyun-cc/shw-gf-lib/middleware"
	"github.com/shyun-cc/shw-gf-lib/tracex"
	"github.com/shyun-cc/shw-gf-lib/uuidutil"

	"github.com/shyun-cc/free-lot/internal/dbutil"
	"github.com/shyun-cc/free-lot/internal/modules/parking"
)

type api struct {
	db              *sql.DB
	lots            *parking.Store
	access          access
	chargingEnabled bool
	demoPayments    bool
}

func (a api) bind(server *ghttp.Server) {
	server.BindMiddleware("/api/v1/*", middleware.Trace, recoverAPI)
	server.BindMiddleware("/health", middleware.Trace)
	server.BindStatusHandler(http.StatusNotFound, func(r *ghttp.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/") && r.Response.BufferLength() == 0 {
			writeError(r, http.StatusNotFound, "not found")
		}
	})
	server.BindHandler("GET:/health", a.health)
	server.BindHandler("GET:/api/v1/lots", a.access.require(a.listLots))
	server.BindHandler("POST:/api/v1/lots", a.access.require(a.createLot))
	server.BindHandler("GET:/api/v1/lots/:lotID", a.access.require(a.getLot, operator))
	server.BindHandler("PUT:/api/v1/lots/:lotID", a.access.require(a.updateLot))
	server.BindHandler("DELETE:/api/v1/lots/:lotID", a.access.require(a.deleteLot))
	server.BindHandler("GET:/api/v1/lots/:lotID/spaces", a.access.require(a.listSpaces, operator))
	a.bindBusiness(server)
	a.bindWebAPI(server)
}

func (a api) health(r *ghttp.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.db.PingContext(ctx); err != nil {
		writeFailure(r, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"}, "database unavailable", "cause", err.Error())
		return
	}
	writeJSON(r, http.StatusOK, map[string]string{"status": "ok"})
}

func (a api) listLots(r *ghttp.Request) {
	lots, err := a.lots.List(r.Context())
	writeResult(r, http.StatusOK, lots, err)
}

func (a api) createLot(r *ghttp.Request) {
	input, ok := readJSON[parking.LotInput](r)
	if !ok {
		return
	}
	lot, err := a.lots.Create(r.Context(), input)
	if err == nil {
		r.Response.Header().Set("Location", "/api/v1/lots/"+lot.ID)
	}
	writeResult(r, http.StatusCreated, lot, err)
}

func (a api) getLot(r *ghttp.Request) {
	id, ok := readLotID(r)
	if !ok {
		return
	}
	lot, err := a.lots.Get(r.Context(), id)
	writeResult(r, http.StatusOK, lot, err)
}

func (a api) updateLot(r *ghttp.Request) {
	id, ok := readLotID(r)
	if !ok {
		return
	}
	input, ok := readJSON[parking.LotInput](r)
	if !ok {
		return
	}
	lot, err := a.lots.Update(r.Context(), id, input)
	writeResult(r, http.StatusOK, lot, err)
}

func (a api) deleteLot(r *ghttp.Request) {
	id, ok := readLotID(r)
	if !ok {
		return
	}
	writeResult(r, http.StatusNoContent, nil, a.lots.Delete(r.Context(), id))
}

func (a api) listSpaces(r *ghttp.Request) {
	id, ok := readLotID(r)
	if !ok {
		return
	}
	spaces, err := a.lots.ListSpaces(r.Context(), id)
	writeResult(r, http.StatusOK, spaces, err)
}

func readLotID(r *ghttp.Request) (string, bool) {
	id, err := uuidutil.Empty(r.GetRouter("lotID").String()).ParsePtr()
	if err != nil || id == nil {
		writeError(r, http.StatusBadRequest, "invalid lot ID")
		return "", false
	}
	return id.String(), true
}

func readJSON[T any](r *ghttp.Request) (T, bool) {
	var input *T
	decoder := json.NewDecoder(bytes.NewReader(r.GetBody()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input == nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeError(r, http.StatusBadRequest, "invalid JSON body")
		var zero T
		return zero, false
	}
	return *input, true
}

func writeResult(r *ghttp.Request, status int, value any, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503", "23505":
			err = dbutil.ErrConflict
		case "22007", "22008", "22P02", "23514":
			err = dbutil.ErrInvalid
		}
	}
	switch {
	case err == nil:
		writeJSON(r, status, value)
	case errors.Is(err, parking.ErrInvalidLot), errors.Is(err, dbutil.ErrInvalid):
		writeError(r, http.StatusBadRequest, err.Error())
	case errors.Is(err, parking.ErrNotFound), errors.Is(err, sql.ErrNoRows):
		writeError(r, http.StatusNotFound, err.Error())
	case errors.Is(err, parking.ErrConflict), errors.Is(err, dbutil.ErrConflict):
		writeError(r, http.StatusConflict, err.Error())
	default:
		writeError(r, http.StatusInternalServerError, "internal server error", "cause", err.Error())
	}
}

func recoverAPI(r *ghttp.Request) {
	r.Middleware.Next()
	if r.GetError() != nil {
		r.SetError(nil)
		r.Response.ClearBuffer()
		writeError(r, http.StatusInternalServerError, "internal server error", "handlerPanic", true)
	}
}

func writeError(r *ghttp.Request, status int, message string, fields ...any) {
	writeFailure(r, status, map[string]string{"error": message}, message, fields...)
}

func writeFailure(r *ghttp.Request, status int, body map[string]string, message string, fields ...any) {
	ctx, traceID := tracex.Ensure(r.Context())
	r.SetCtx(ctx)
	values := append([]any{message, "status", status, "method", r.Method}, fields...)
	if status >= http.StatusInternalServerError {
		glog.Error(ctx, values...)
	} else {
		glog.Warning(ctx, values...)
	}
	body["traceId"] = traceID
	writeJSON(r, status, body)
}

func writeJSON(r *ghttp.Request, status int, value any) {
	r.Response.WriteHeader(status)
	if value != nil {
		r.Response.WriteJson(value)
	}
}
