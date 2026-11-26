package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/shyun-cc/free-lot/internal/modules/parking"
	"github.com/shyun-cc/free-lot/internal/modules/reporting"
	"github.com/shyun-cc/free-lot/internal/testdb"
)

func TestAccessConfiguration(t *testing.T) {
	const lot = "f95c57e4-4c3b-43d2-bb49-6e5b9062885b"
	key := strings.Repeat("a", 32)
	for _, scoped := range []string{
		`[{"token":"short","role":"gate","lotIds":["` + lot + `"]}]`,
		`[{"token":"` + key + `","role":"gate","lotIds":["` + lot + `"]}]`,
		`[{"token":"` + strings.Repeat("b", 32) + `","role":"admin","lotIds":["` + lot + `"]}]`,
	} {
		if _, err := loadAccess(key, scoped); err == nil {
			t.Errorf("accepted invalid scoped credential")
		}
	}
	if (credential{Role: gate, LotIDs: []string{lot}}).allows(lot, reporter) {
		t.Fatal("gate credential allowed to read reporting")
	}
}

type testAPI struct {
	base   string
	client *http.Client
}

func (a testAPI) request(method, path, token string, input any) (int, []byte, error) {
	payload, err := json.Marshal(input)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(method, a.base+"/api/v1"+path, bytes.NewReader(payload))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return res.StatusCode, data, err
}

func apiCall[T any](t *testing.T, a testAPI, method, path, token string, input any, status int) T {
	t.Helper()
	got, data, err := a.request(method, path, token, input)
	if err != nil || got != status {
		t.Fatalf("%s %s = %d %s (%v), want %d", method, path, got, data, err, status)
	}
	var value T
	if status < 300 && status != http.StatusNoContent {
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatalf("decode %s %s: %v, body %s", method, path, err, data)
		}
	}
	return value
}

func serveTestAPI(t *testing.T, a api, name string) testAPI {
	t.Helper()
	server := ghttp.GetServer(fmt.Sprintf("%s-%d", name, time.Now().UnixNano()))
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.SetGraceful(false)
	a.bind(server)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	return testAPI{fmt.Sprintf("http://127.0.0.1:%d", server.GetListenedPort()), &http.Client{Timeout: 5 * time.Second}}
}

type resourceID struct {
	ID string `json:"id"`
}

func TestPostgresBusinessAPI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	db := testdb.Open(t, ctx)
	parkingStore := parking.NewStore(db)
	createLot := func(code, currency string) string {
		t.Helper()
		lot, err := parkingStore.Create(ctx, parking.LotInput{Code: code, Name: code, TimeZone: "UTC", Currency: currency})
		if err != nil {
			t.Fatal(err)
		}
		return lot.ID
	}
	north, south := createLot("NORTH", "CNY"), createLot("SOUTH", "USD")
	n, s := "/lots/"+north, "/lots/"+south
	adminKey, gateKey, reportKey, chargerKey := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	operatorKey, ownerKey, otherOwnerKey := strings.Repeat("e", 32), strings.Repeat("f", 32), strings.Repeat("g", 32)
	scoped, err := json.Marshal([]credential{
		{Token: operatorKey, Role: operator, LotIDs: []string{north}},
		{Token: ownerKey, Role: owner, LotIDs: []string{north}, Plate: " test-1 "},
		{Token: otherOwnerKey, Role: owner, LotIDs: []string{north}, Plate: "TEST-2"},
		{Token: gateKey, Role: gate, LotIDs: []string{north}},
		{Token: reportKey, Role: reporter, LotIDs: []string{north}},
		{Token: chargerKey, Role: charger, LotIDs: []string{north}},
	})
	if err != nil {
		t.Fatal(err)
	}
	access, err := loadAccess(adminKey, string(scoped))
	if err != nil {
		t.Fatal(err)
	}
	app := api{db: db, lots: parkingStore, access: access, chargingEnabled: true, demoPayments: true}
	a := serveTestAPI(t, app, "charging-on")
	post := func(path string, input any) string {
		t.Helper()
		return apiCall[resourceID](t, a, "POST", path, adminKey, input, 201).ID
	}
	now := time.Now().UTC().Truncate(time.Second)
	early := now.Add(-91 * time.Minute)
	apiCall[any](t, a, "GET", "/lots", "", nil, 401)
	build := post(n+"/buildings", map[string]any{"code": "B1", "name": "North building"})
	apiCall[any](t, a, "GET", s+"/buildings/"+build, adminKey, nil, 404)
	apiCall[any](t, a, "POST", s+"/units", adminKey, map[string]any{"buildingId": build, "code": "101"}, 409)
	unit := post(n+"/units", map[string]any{"buildingId": build, "code": "101"})
	resident := post(n+"/occupants", map[string]any{"unitId": unit, "kind": "resident", "name": "Resident"})
	post(n+"/occupants", map[string]any{"unitId": unit, "kind": "merchant", "name": "Merchant"})
	vehicle := post(n+"/vehicles", map[string]any{"occupantId": resident, "plate": " test-1 "})
	northSpace, southSpace := post(n+"/spaces", map[string]any{"code": "A-01"}), post(s+"/spaces", map[string]any{"code": "A-01"})
	binding := map[string]any{"vehicleId": vehicle, "spaceId": southSpace, "validFrom": early, "validUntil": now}
	apiCall[any](t, a, "POST", n+"/space-bindings", adminKey, binding, 409)
	binding["spaceId"] = northSpace
	post(n+"/space-bindings", binding)
	apiCall[any](t, a, "POST", n+"/space-bindings", adminKey, binding, 409)

	nLane := post(n+"/lanes", map[string]any{"code": "G1", "direction": "bidirectional"})
	sLane := post(s+"/lanes", map[string]any{"code": "G1", "direction": "bidirectional"})
	tariff := func(at time.Time, price int) map[string]any {
		return map[string]any{"effectiveFrom": at, "freeMinutes": 0, "stepMinutes": 15, "stepPriceMinor": price}
	}
	nTariff := post(n+"/tariff-versions", tariff(early.Add(-time.Hour), 100))
	post(s+"/tariff-versions", tariff(early.Add(-time.Hour), 200))
	post(s+"/monthly-passes", map[string]any{"plate": "TEST-1", "validFrom": early, "validUntil": now})
	post(n+"/monthly-passes", map[string]any{"plate": "TEST-1", "validFrom": now.Add(time.Hour), "validUntil": now.Add(24 * time.Hour)})
	post(n+"/monthly-passes", map[string]any{"plate": "TEST-2", "validFrom": early, "validUntil": now})

	entry := parking.Entry{EventID: "event-1", LaneID: nLane, Plate: "test-1", OccurredAt: early}
	apiCall[any](t, a, "POST", s+"/gate/entries", gateKey, entry, 403)
	apiCall[any](t, a, "POST", s+"/gate/entries", adminKey, entry, 404)
	var entryResults [2]parking.Session
	var wg sync.WaitGroup
	for i := range entryResults {
		wg.Go(func() {
			status, data, err := a.request("POST", n+"/gate/entries", gateKey, entry)
			if err != nil || status != 200 {
				t.Errorf("concurrent entry: %d %s %v", status, data, err)
				return
			}
			if err := json.Unmarshal(data, &entryResults[i]); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	nSession := entryResults[0]
	if nSession.ID == "" || nSession.ID != entryResults[1].ID || nSession.TariffVersionID != nTariff ||
		nSession.SpaceID == nil || *nSession.SpaceID != northSpace || nSession.MonthlyPassValid == nil || *nSession.MonthlyPassValid {
		t.Fatalf("unexpected idempotent north entry: %+v %+v", entryResults[0], entryResults[1])
	}
	changed := entry
	changed.Plate = "TEST-2"
	apiCall[any](t, a, "POST", n+"/gate/entries", gateKey, changed, 409)
	changed = entry
	changed.LaneID = sLane
	sSession := apiCall[parking.Session](t, a, "POST", s+"/gate/entries", adminKey, changed, 200)
	if sSession.ID == nSession.ID || sSession.MonthlyPassValid == nil || !*sSession.MonthlyPassValid {
		t.Fatalf("unexpected south session: %+v", sSession)
	}
	apiCall[any](t, a, "GET", s+"/sessions/"+nSession.ID, adminKey, nil, 404)
	post(n+"/tariff-versions", tariff(now.Add(-time.Hour), 900))
	policy := map[string]any{"enabled": true, "minimumWh": 5000, "discountMinutes": 30}
	apiCall[any](t, a, "PUT", n+"/charging/policy", adminKey, policy, 200)

	nExit := parking.ExitRequest{Plate: "test-1", LaneID: nLane}
	q0 := apiCall[parking.ExitQuote](t, a, "POST", n+"/gate/exit-quotes", gateKey, nExit, 201)
	if q0.GrossMinor != 700 || q0.DueMinor != 700 || q0.Release {
		t.Fatalf("expected locked tariff and unpaid quote: %+v", q0)
	}
	order := map[string]any{"sourceOrderId": "settled-1", "plate": "TEST-1", "energyWh": 5000,
		"startedAt": early.Add(-time.Minute), "finishedAt": early.Add(30 * time.Minute)}
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", gateKey, order, 403)
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", chargerKey, order, 200)
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", chargerKey, order, 200)
	apiCall[any](t, a, "POST", s+"/charging/settled-orders", adminKey, order, 409)
	order["energyWh"] = 4999
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", chargerKey, order, 409)
	order["sourceOrderId"] = "under-threshold"
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", chargerKey, order, 200)
	confirm := func(q parking.ExitQuote) parking.ExitConfirmation {
		return parking.ExitConfirmation{QuoteID: q.ID, ReceivedMinor: &q.DueMinor}
	}
	apiCall[any](t, a, "POST", n+"/gate/exit-confirmations", gateKey, confirm(q0), 409)
	q := apiCall[parking.ExitQuote](t, a, "POST", n+"/gate/exit-quotes", gateKey, nExit, 201)
	qOther := apiCall[parking.ExitQuote](t, a, "POST", n+"/gate/exit-quotes", gateKey, nExit, 201)
	if q.ChargingMinutes != 30 || q.DueMinor != 500 || q.DiscountMinor != 200 {
		t.Fatalf("unexpected discounted quote: %+v", q)
	}
	operatorIdentity := apiCall[webAccess](t, a, "GET", "/access/me", operatorKey, nil, 200)
	ownerIdentity := apiCall[webAccess](t, a, "GET", "/access/me", ownerKey, nil, 200)
	if len(operatorIdentity.Lots) != 1 || operatorIdentity.Lots[0].ID != north ||
		len(ownerIdentity.Lots) != 1 || ownerIdentity.Lots[0].ID != north ||
		operatorIdentity.DemoPayments || !ownerIdentity.DemoPayments || ownerIdentity.Plate != "TEST-1" {
		t.Fatalf("unexpected identities: %+v %+v", operatorIdentity, ownerIdentity)
	}
	apiCall[any](t, a, "GET", "/lots", operatorKey, nil, 403)
	type activePage struct {
		Items   []parking.Session
		HasMore bool
	}
	active := apiCall[activePage](t, a, "GET", n+"/sessions?plate=test-1&page=1", operatorKey, nil, 200)
	if len(active.Items) != 1 || active.Items[0].ID != nSession.ID || active.HasMore {
		t.Fatalf("unexpected active sessions: %+v", active)
	}
	apiCall[any](t, a, "GET", s+"/sessions", operatorKey, nil, 403)
	apiCall[any](t, a, "GET", n+"/gate/events", ownerKey, nil, 403)
	apiCall[any](t, a, "GET", s+"/owner/parking", ownerKey, nil, 403)
	apiCall[any](t, a, "GET", n+"/owner/parking", adminKey, nil, 403)
	empty := apiCall[*parking.OwnerBill](t, a, "GET", n+"/owner/parking", otherOwnerKey, nil, 200)
	if empty != nil {
		t.Fatalf("unexpected other owner's bill: %+v", empty)
	}
	passes := apiCall[[]parking.PassInput](t, a, "GET", n+"/owner/monthly-passes", ownerKey, nil, 200)
	if len(passes) != 1 || passes[0].Plate != "TEST-1" || !passes[0].ValidFrom.Equal(now.Add(time.Hour)) {
		t.Fatalf("unexpected owner's passes: %+v", passes)
	}
	bill := apiCall[parking.OwnerBill](t, a, "GET", n+"/owner/parking", ownerKey, nil, 200)
	if bill.SessionID != nSession.ID || bill.GrossMinor != q.GrossMinor || bill.DueMinor != q.DueMinor ||
		bill.ChargingMinutes != q.ChargingMinutes || bill.ChargingWh != 5000 {
		t.Fatalf("unexpected owner's bill: %+v", bill)
	}
	payment := demoPayment{
		SessionID: bill.SessionID, QuotedAt: bill.QuotedAt, GrossMinor: &bill.GrossMinor,
		DueMinor: &bill.DueMinor, ChargingMinutes: &bill.ChargingMinutes, ChargingWh: &bill.ChargingWh,
	}
	apiCall[any](t, a, "POST", n+"/owner/demo-payment", otherOwnerKey, payment, 409)
	expired := payment
	expired.QuotedAt = now.Add(-6 * time.Minute)
	apiCall[any](t, a, "POST", n+"/owner/demo-payment", ownerKey, expired, 409)
	changedPayment := payment
	changedPayment.DueMinor = new(int64)
	apiCall[any](t, a, "POST", n+"/owner/demo-payment", ownerKey, changedPayment, 409)
	confirmation := apiCall[map[string]string](t, a, "POST", n+"/owner/demo-payment", ownerKey, payment, 200)
	if confirmation["status"] != "simulated" {
		t.Fatalf("unexpected demo confirmation: %+v", confirmation)
	}
	stillActive := apiCall[activePage](t, a, "GET", n+"/sessions", operatorKey, nil, 200)
	if len(stillActive.Items) != 1 || stillActive.Items[0].ID != nSession.ID {
		t.Fatalf("demo payment unexpectedly changed active sessions: %+v", stillActive)
	}
	wrong := confirm(q)
	wrong.ReceivedMinor = new(int64)
	apiCall[any](t, a, "POST", n+"/gate/exit-confirmations", gateKey, wrong, 409)
	apiCall[any](t, a, "POST", s+"/gate/exit-confirmations", adminKey, confirm(q), 404)
	// Force a failure after redemption is attempted. The order must remain
	// eligible and the session must remain open when the transaction rolls back.
	if _, err := db.ExecContext(ctx, "ALTER TABLE parking_sessions ADD CONSTRAINT test_block_exit CHECK (exited_at IS NULL)"); err != nil {
		t.Fatal(err)
	}
	apiCall[any](t, a, "POST", n+"/gate/exit-confirmations", gateKey, confirm(q), 400)
	var beforeRetry int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM charging_redemptions WHERE lot_id = $1", north).
		Scan(&beforeRetry); err != nil || beforeRetry != 0 {
		t.Fatalf("failed close left %d redemptions: %v", beforeRetry, err)
	}
	stillOpen := apiCall[parking.Session](t, a, "GET", n+"/sessions/"+nSession.ID, gateKey, nil, 200)
	if stillOpen.ExitedAt != nil {
		t.Fatal("failed close ended the session")
	}
	if _, err := db.ExecContext(ctx, "ALTER TABLE parking_sessions DROP CONSTRAINT test_block_exit"); err != nil {
		t.Fatal(err)
	}
	var releases [2]parking.ExitQuote
	for i := range releases {
		wg.Go(func() {
			status, data, err := a.request("POST", n+"/gate/exit-confirmations", gateKey, confirm(q))
			if err != nil || status != 200 {
				t.Errorf("concurrent confirmation: %d %s %v", status, data, err)
				return
			}
			if err := json.Unmarshal(data, &releases[i]); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if !releases[0].Release || !releases[1].Release || !releases[0].ConfirmedAt.Equal(*releases[1].ConfirmedAt) {
		t.Fatalf("unexpected confirmations: %+v %+v", releases[0], releases[1])
	}
	apiCall[any](t, a, "POST", n+"/gate/exit-confirmations", gateKey, confirm(qOther), 409)
	after := apiCall[parking.Session](t, a, "POST", n+"/gate/entries", gateKey, entry, 200)
	if after.ID != nSession.ID || after.ExitedAt == nil {
		t.Fatalf("closed entry replay: %+v", after)
	}
	type eventPage struct{ Items []parking.GateEvent }
	records := apiCall[eventPage](t, a, "GET", n+"/gate/events?plate=TEST-1", operatorKey, nil, 200)
	if len(records.Items) != 2 || records.Items[0].Direction != "exit" ||
		records.Items[0].SessionID != nSession.ID || records.Items[0].LaneCode != "G1" ||
		records.Items[1].EventID != entry.EventID {
		t.Fatalf("unexpected gate records: %+v", records)
	}
	apiCall[any](t, a, "POST", n+"/owner/demo-payment", ownerKey, payment, 409)
	var redeemed, events int
	if err := db.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM charging_redemptions WHERE lot_id = $1 AND session_id = $2 AND source_order_id = 'settled-1'),
		(SELECT count(*) FROM gate_entry_events WHERE lot_id = $1)`, north, nSession.ID).Scan(&redeemed, &events); err != nil || redeemed != 1 || events != 1 {
		t.Fatalf("north redemption and gate records = %d, %d (%v)", redeemed, events, err)
	}

	app.chargingEnabled = false
	app.demoPayments = false
	off := serveTestAPI(t, app, "charging-off")
	apiCall[any](t, off, "POST", n+"/charging/settled-orders", chargerKey, order, 404)
	apiCall[any](t, off, "POST", n+"/owner/demo-payment", ownerKey, payment, 404)
	sq := apiCall[parking.ExitQuote](t, off, "POST", s+"/gate/exit-quotes", adminKey, parking.ExitRequest{SessionID: sSession.ID, LaneID: sLane}, 201)
	if sq.DueMinor != 0 || sq.ChargingMinutes != 0 || sq.Currency != "USD" || sq.GrossMinor != 1400 {
		t.Fatalf("south monthly pass and disabled charging: %+v", sq)
	}
	apiCall[parking.ExitQuote](t, off, "POST", s+"/gate/exit-confirmations", adminKey, confirm(sq), 200)
	qp := url.Values{"from": {early.Format(time.RFC3339)}, "until": {now.Add(time.Minute).Format(time.RFC3339)}}
	reportPath := "/reports/summary?" + qp.Encode()
	report := apiCall[reporting.Summary](t, a, "GET", reportPath, reportKey, nil, 200)
	if len(report.Lots) != 1 || report.Lots[0].LotID != north || report.Entries != 1 || report.Exits != 1 ||
		len(report.Currencies) != 1 || report.Currencies[0].ReceivedMinor != 500 || report.Currencies[0].DiscountMinor != 200 {
		t.Fatalf("scoped report: %+v", report)
	}
	apiCall[any](t, a, "GET", reportPath+"&lotId="+south, reportKey, nil, 403)
	apiCall[any](t, a, "GET", reportPath, gateKey, nil, 403)
	report = apiCall[reporting.Summary](t, a, "GET", reportPath, adminKey, nil, 200)
	if len(report.Lots) != 2 || len(report.Currencies) != 2 || report.Entries != 2 || report.Exits != 2 ||
		report.Currencies[1].Currency != "USD" || report.Currencies[1].DiscountMinor != 1400 {
		t.Fatalf("installation report: %+v", report)
	}
	// A settled order spanning two parking sessions is intentionally ambiguous.
	if _, err := db.ExecContext(ctx, `INSERT INTO parking_sessions
		(lot_id, plate, entry_lane_id, exit_lane_id, tariff_version_id, entered_at, exited_at)
		VALUES ($1, 'AMBIG', $2, $2, $3, $4, $5)`,
		north, nLane, nTariff, early.Add(-30*time.Minute), early); err != nil {
		t.Fatal(err)
	}
	apiCall[parking.Session](t, a, "POST", n+"/gate/entries", gateKey,
		parking.Entry{EventID: "event-ambig", LaneID: nLane, Plate: "AMBIG", OccurredAt: early}, 200)
	order = map[string]any{"sourceOrderId": "over-two-sessions", "plate": "AMBIG", "energyWh": 5000,
		"startedAt": early.Add(-time.Minute), "finishedAt": early.Add(time.Minute)}
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", chargerKey, order, 200)
	ambiguous := apiCall[parking.ExitQuote](t, a, "POST", n+"/gate/exit-quotes", gateKey,
		parking.ExitRequest{Plate: "AMBIG", LaneID: nLane}, 201)
	if ambiguous.ChargingMinutes != 0 || ambiguous.DueMinor != ambiguous.GrossMinor {
		t.Fatalf("ambiguous overlap was applied: %+v", ambiguous)
	}

	// The installation switch bypasses an otherwise eligible order and policy.
	order["sourceOrderId"], order["startedAt"] = "unique-session", early
	apiCall[any](t, a, "POST", n+"/charging/settled-orders", chargerKey, order, 200)
	withCharging := apiCall[parking.ExitQuote](t, a, "POST", n+"/gate/exit-quotes", gateKey,
		parking.ExitRequest{Plate: "AMBIG", LaneID: nLane}, 201)
	withoutCharging := apiCall[parking.ExitQuote](t, off, "POST", n+"/gate/exit-quotes", gateKey,
		parking.ExitRequest{Plate: "AMBIG", LaneID: nLane}, 201)
	if withCharging.ChargingMinutes != 30 || withoutCharging.ChargingMinutes != 0 ||
		withoutCharging.DueMinor != withoutCharging.GrossMinor {
		t.Fatalf("charging switch: on %+v, off %+v", withCharging, withoutCharging)
	}
	apiCall[parking.ExitQuote](t, off, "POST", n+"/gate/exit-confirmations", gateKey, confirm(withoutCharging), 200)

}
