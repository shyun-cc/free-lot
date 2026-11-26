package main

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/shyun-cc/free-lot/internal/dbutil"
	"github.com/shyun-cc/free-lot/internal/modules/parking"
)

type webAccess struct {
	Role            role          `json:"role"`
	Lots            []parking.Lot `json:"lots"`
	Plate           string        `json:"plate,omitempty"`
	ChargingEnabled bool          `json:"chargingEnabled"`
	DemoPayments    bool          `json:"demoPayments"`
}

func (a api) bindWebAPI(server *ghttp.Server) {
	server.BindHandler("GET:/api/v1/access/me", a.webIdentity)
	bindWebList(a, server, "/sessions", a.lots.ActiveSessions)
	bindWebList(a, server, "/gate/events", a.lots.GateEvents)
	server.BindHandler("GET:"+lotPath+"/owner/parking", a.ownerOnly(func(r *ghttp.Request, lot, plate string) {
		bill, err := a.lots.PreviewBill(r.Context(), lot, plate, time.Time{}, a.chargingEnabled)
		writeResult(r, http.StatusOK, bill, err)
	}))
	server.BindHandler("GET:"+lotPath+"/owner/monthly-passes", a.ownerOnly(func(r *ghttp.Request, lot, plate string) {
		passes, err := a.lots.OwnerPasses(r.Context(), lot, plate)
		writeResult(r, http.StatusOK, passes, err)
	}))
	if a.demoPayments {
		server.BindHandler("POST:"+lotPath+"/owner/demo-payment", a.ownerOnly(a.confirmDemoPayment))
	}
}

func (a api) webIdentity(r *ghttp.Request) {
	entry, ok := a.access.authenticate(r)
	if !ok {
		return
	}
	result := webAccess{Role: entry.Role, Lots: []parking.Lot{}, Plate: entry.Plate,
		ChargingEnabled: a.chargingEnabled, DemoPayments: a.demoPayments && entry.Role == owner}
	if entry.Role == admin {
		lots, err := a.lots.List(r.Context())
		result.Lots = lots
		writeResult(r, http.StatusOK, result, err)
		return
	}
	if !entry.allows("", operator, owner) {
		forbidden(r)
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `SELECT id, code, name, time_zone, currency, created_at
		FROM parking_lots WHERE id = ANY($1::uuid[]) ORDER BY code`, entry.LotIDs)
	if err != nil {
		writeResult(r, 0, nil, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var lot parking.Lot
		if err := rows.Scan(&lot.ID, &lot.Code, &lot.Name, &lot.TimeZone, &lot.Currency, &lot.CreatedAt); err != nil {
			writeResult(r, 0, nil, err)
			return
		}
		result.Lots = append(result.Lots, lot)
	}
	writeResult(r, http.StatusOK, result, rows.Err())
}

func bindWebList[T any](a api, server *ghttp.Server, path string, list func(context.Context, string, string, int) ([]T, error)) {
	server.BindHandler("GET:"+lotPath+path, a.access.require(func(r *ghttp.Request) {
		lot, ok := readLotID(r)
		if !ok {
			return
		}
		query := r.URL.Query()
		plate := dbutil.Plate(query.Get("plate"))
		page := 1
		var err error
		if value := query.Get("page"); value != "" {
			page, err = strconv.Atoi(value)
		}
		if err != nil || page < 1 || page > 1_000_000 || (plate != "" && !dbutil.Text(plate, 32)) {
			writeResult(r, 0, nil, dbutil.ErrInvalid)
			return
		}
		if _, err := a.lots.Get(r.Context(), lot); err != nil {
			writeResult(r, 0, nil, err)
			return
		}
		items, err := list(r.Context(), lot, plate, (page-1)*parking.WebPageSize)
		more := len(items) > parking.WebPageSize
		if more {
			items = items[:parking.WebPageSize]
		}
		writeResult(r, http.StatusOK, struct {
			Items   []T  `json:"items"`
			HasMore bool `json:"hasMore"`
		}{items, more}, err)
	}, operator))
}

func (a api) ownerOnly(handle func(*ghttp.Request, string, string)) func(*ghttp.Request) {
	return func(r *ghttp.Request) {
		entry, ok := a.access.authenticate(r)
		if !ok {
			return
		}
		lot, ok := readLotID(r)
		if !ok {
			return
		}
		if entry.Role != owner || !entry.allows(lot, owner) {
			forbidden(r)
			return
		}
		handle(r, lot, entry.Plate)
	}
}

type demoPayment struct {
	SessionID       string    `json:"sessionId"`
	QuotedAt        time.Time `json:"quotedAt"`
	GrossMinor      *int64    `json:"grossMinor"`
	DueMinor        *int64    `json:"dueMinor"`
	ChargingMinutes *int32    `json:"chargingMinutes"`
	ChargingWh      *int32    `json:"chargingWh"`
}

func (a api) confirmDemoPayment(r *ghttp.Request, lot, plate string) {
	input, ok := readJSON[demoPayment](r)
	if !ok {
		return
	}
	if !dbutil.ValidID(input.SessionID) || input.QuotedAt.IsZero() || input.GrossMinor == nil ||
		input.DueMinor == nil || input.ChargingMinutes == nil || input.ChargingWh == nil {
		writeResult(r, 0, nil, dbutil.ErrInvalid)
		return
	}
	now := dbutil.Timestamp(time.Now())
	at := dbutil.Timestamp(input.QuotedAt)
	if at.After(now) || !now.Before(at.Add(5*time.Minute)) {
		writeResult(r, 0, nil, dbutil.ErrConflict)
		return
	}
	bill, err := a.lots.PreviewBill(r.Context(), lot, plate, at, a.chargingEnabled)
	if err != nil {
		writeResult(r, 0, nil, err)
		return
	}
	if bill == nil || bill.SessionID != input.SessionID || bill.GrossMinor != *input.GrossMinor ||
		bill.DueMinor != *input.DueMinor || bill.ChargingMinutes != *input.ChargingMinutes || bill.ChargingWh != *input.ChargingWh {
		writeResult(r, 0, nil, dbutil.ErrConflict)
		return
	}
	writeResult(r, http.StatusOK, struct {
		Status      string    `json:"status"`
		ConfirmedAt time.Time `json:"confirmedAt"`
	}{"simulated", now}, nil)
}
