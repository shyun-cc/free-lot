package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/shyun-cc/free-lot/internal/dbutil"
	"github.com/shyun-cc/free-lot/internal/modules/charging"
	"github.com/shyun-cc/free-lot/internal/modules/parking"
	"github.com/shyun-cc/free-lot/internal/modules/property"
	"github.com/shyun-cc/free-lot/internal/modules/reporting"
)

const lotPath = "/api/v1/lots/:lotID"

func (a api) bindBusiness(server *ghttp.Server) {
	propertyStore := property.Store{DB: a.db}
	bindCatalog(a, server, "/buildings", property.Buildings, propertyStore.SaveBuilding, true)
	bindCatalog(a, server, "/units", property.Units, propertyStore.SaveUnit, true)
	bindCatalog(a, server, "/occupants", property.Occupants, propertyStore.SaveOccupant, true)
	bindCatalog(a, server, "/vehicles", property.Vehicles, propertyStore.SaveVehicle, true)
	bindCatalog(a, server, "/space-bindings", property.Bindings, propertyStore.SaveBinding, true)
	bindCatalog(a, server, "/spaces", parking.Spaces, a.lots.SaveSpace, true)
	bindCatalog(a, server, "/lanes", parking.Lanes, a.lots.SaveLane, true)
	bindCatalog(a, server, "/tariff-versions", parking.Tariffs, a.lots.SaveTariff, false)
	bindCatalog(a, server, "/monthly-passes", parking.Passes, a.lots.SavePass, true)

	bindInput(a, server, "POST:"+lotPath+"/gate/entries", gate, http.StatusOK, a.lots.Enter)
	bindInput(a, server, "POST:"+lotPath+"/gate/exit-quotes", gate, http.StatusCreated,
		func(ctx context.Context, lot string, input parking.ExitRequest) (parking.ExitQuote, error) {
			return a.lots.QuoteExit(ctx, lot, input, a.chargingEnabled)
		})
	bindInput(a, server, "POST:"+lotPath+"/gate/exit-confirmations", gate, http.StatusOK,
		func(ctx context.Context, lot string, input parking.ExitConfirmation) (parking.ExitQuote, error) {
			return a.lots.ConfirmExit(ctx, lot, input, a.chargingEnabled)
		})

	server.BindHandler("GET:"+lotPath+"/sessions/:id", a.access.require(func(r *ghttp.Request) {
		lot, id, ok := readResourceIDs(r)
		if !ok {
			return
		}
		session, err := a.lots.GetSession(r.Context(), lot, id)
		writeResult(r, http.StatusOK, session, err)
	}, operator, gate))
	server.BindHandler("GET:/api/v1/reports/summary", a.summary)

	if a.chargingEnabled {
		store := charging.Store{DB: a.db}
		server.BindHandler("GET:"+lotPath+"/charging/policy", a.access.require(func(r *ghttp.Request) {
			lot, ok := readLotID(r)
			if !ok {
				return
			}
			policy, err := store.Policy(r.Context(), lot)
			writeResult(r, http.StatusOK, policy, err)
		}, operator))
		bindInput(a, server, "PUT:"+lotPath+"/charging/policy", operator, http.StatusOK, store.SavePolicy)
		bindInput(a, server, "POST:"+lotPath+"/charging/settled-orders", charger, http.StatusOK, store.Record)
	}
}

func bindInput[T, R any](a api, server *ghttp.Server, route string, allowed role, status int,
	run func(context.Context, string, T) (R, error),
) {
	server.BindHandler(route, a.access.require(func(r *ghttp.Request) {
		lot, ok := readLotID(r)
		if !ok {
			return
		}
		input, ok := readJSON[T](r)
		if !ok {
			return
		}
		value, err := run(r.Context(), lot, input)
		writeResult(r, status, value, err)
	}, allowed))
}

func bindCatalog[T any](a api, server *ghttp.Server, suffix string, catalog dbutil.Catalog,
	save func(context.Context, string, string, T) (json.RawMessage, error), mutable bool,
) {
	path := lotPath + suffix
	// Preserve the original shape of the spaces list.
	if suffix != "/spaces" {
		server.BindHandler("GET:"+path, a.access.require(func(r *ghttp.Request) {
			lot, ok := readLotID(r)
			if !ok {
				return
			}
			value, err := catalog.List(r.Context(), a.db, lot)
			writeResult(r, http.StatusOK, value, err)
		}, operator))
	}
	server.BindHandler("GET:"+path+"/:id", a.access.require(func(r *ghttp.Request) {
		lot, id, ok := readResourceIDs(r)
		if !ok {
			return
		}
		value, err := catalog.Get(r.Context(), a.db, lot, id)
		writeResult(r, http.StatusOK, value, err)
	}, operator))
	bindInput(a, server, "POST:"+path, operator, http.StatusCreated,
		func(ctx context.Context, lot string, input T) (json.RawMessage, error) {
			return save(ctx, lot, "", input)
		})
	if !mutable {
		return
	}
	server.BindHandler("PUT:"+path+"/:id", a.access.require(func(r *ghttp.Request) {
		lot, id, ok := readResourceIDs(r)
		if !ok {
			return
		}
		input, ok := readJSON[T](r)
		if !ok {
			return
		}
		value, err := save(r.Context(), lot, id, input)
		writeResult(r, http.StatusOK, value, err)
	}, operator))
	server.BindHandler("DELETE:"+path+"/:id", a.access.require(func(r *ghttp.Request) {
		lot, id, ok := readResourceIDs(r)
		if !ok {
			return
		}
		_, err := catalog.Delete(r.Context(), a.db, lot, id)
		writeResult(r, http.StatusNoContent, nil, err)
	}, operator))
}

func readResourceIDs(r *ghttp.Request) (string, string, bool) {
	lot, ok := readLotID(r)
	if !ok {
		return "", "", false
	}
	id := r.GetRouter("id").String()
	if !dbutil.ValidID(id) {
		writeResult(r, 0, nil, dbutil.ErrInvalid)
		return "", "", false
	}
	return lot, id, true
}

func (a api) summary(r *ghttp.Request) {
	entry, ok := a.access.authenticate(r)
	if !ok {
		return
	}
	if !entry.allows("", operator, reporter) {
		forbidden(r)
		return
	}
	query := r.URL.Query()
	from, fromErr := time.Parse(time.RFC3339Nano, query.Get("from"))
	until, untilErr := time.Parse(time.RFC3339Nano, query.Get("until"))
	if fromErr != nil || untilErr != nil {
		writeResult(r, 0, nil, dbutil.ErrInvalid)
		return
	}
	lots := query["lotId"]
	all := len(lots) == 0 && entry.Role == admin
	if len(lots) == 0 {
		lots = entry.LotIDs
	}
	for _, lot := range lots {
		if !dbutil.ValidID(lot) {
			writeResult(r, 0, nil, dbutil.ErrInvalid)
			return
		}
		if !entry.allows(lot, operator, reporter) {
			forbidden(r)
			return
		}
	}
	summary, err := reporting.Aggregate(r.Context(), a.db, from, until, all, lots)
	writeResult(r, http.StatusOK, summary, err)
}
