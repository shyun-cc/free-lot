package reporting

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

type Amounts struct {
	GrossMinor      int64 `json:"grossMinor"`
	DiscountMinor   int64 `json:"discountMinor"`
	ReceivableMinor int64 `json:"receivableMinor"`
	ReceivedMinor   int64 `json:"receivedMinor"`
}

type Lot struct {
	LotID    string `json:"lotId"`
	Code     string `json:"code"`
	Currency string `json:"currency"`
	Entries  int64  `json:"entries"`
	Exits    int64  `json:"exits"`
	Amounts
}

type Currency struct {
	Currency string `json:"currency"`
	Amounts
}

type Summary struct {
	From       time.Time  `json:"from"`
	Until      time.Time  `json:"until"`
	Entries    int64      `json:"entries"`
	Exits      int64      `json:"exits"`
	Lots       []Lot      `json:"lots"`
	Currencies []Currency `json:"currencies"`
}

// allLots must only be set for an installation administrator. Otherwise the
// database query always restricts the result to the supplied lot IDs.
func Aggregate(ctx context.Context, db *sql.DB, from, until time.Time, allLots bool, lotIDs []string) (Summary, error) {
	if !dbutil.ValidPeriod(from, until) {
		return Summary{}, dbutil.ErrInvalid
	}
	from, until = dbutil.Timestamp(from), dbutil.Timestamp(until)
	rows, err := db.QueryContext(ctx, `
		SELECT l.id, l.code, l.currency, entries.total, exits.total,
			bills.gross, bills.gross - bills.due, bills.due, bills.received
		FROM parking_lots l
		CROSS JOIN LATERAL (SELECT count(*) AS total FROM parking_sessions s
			WHERE s.lot_id = l.id AND s.entered_at >= $1 AND s.entered_at < $2) entries
		CROSS JOIN LATERAL (SELECT count(*) AS total FROM parking_sessions s
			WHERE s.lot_id = l.id AND s.exited_at >= $1 AND s.exited_at < $2) exits
		CROSS JOIN LATERAL (SELECT COALESCE(sum(q.gross_minor),0) AS gross, COALESCE(sum(q.due_minor),0) AS due,
			COALESCE(sum(q.received_minor),0) AS received FROM parking_exit_quotes q
			WHERE q.lot_id = l.id AND q.confirmed_at >= $1 AND q.confirmed_at < $2) bills
		WHERE $3 OR l.id = ANY(COALESCE($4::uuid[], '{}'))
		ORDER BY l.code`, from, until, allLots, lotIDs)
	if err != nil {
		return Summary{}, err
	}
	defer rows.Close()
	out := Summary{From: from, Until: until, Lots: []Lot{}, Currencies: []Currency{}}
	currencies := make(map[string]Amounts)
	for rows.Next() {
		var lot Lot
		if err := rows.Scan(&lot.LotID, &lot.Code, &lot.Currency, &lot.Entries, &lot.Exits, &lot.GrossMinor,
			&lot.DiscountMinor, &lot.ReceivableMinor, &lot.ReceivedMinor); err != nil {
			return Summary{}, err
		}
		out.Lots = append(out.Lots, lot)
		out.Entries += lot.Entries
		out.Exits += lot.Exits
		total := currencies[lot.Currency]
		total.GrossMinor += lot.GrossMinor
		total.DiscountMinor += lot.DiscountMinor
		total.ReceivableMinor += lot.ReceivableMinor
		total.ReceivedMinor += lot.ReceivedMinor
		currencies[lot.Currency] = total
	}
	if err := rows.Err(); err != nil {
		return Summary{}, err
	}
	for code, total := range currencies {
		out.Currencies = append(out.Currencies, Currency{code, total})
	}
	slices.SortFunc(out.Currencies, func(a, b Currency) int { return strings.Compare(a.Currency, b.Currency) })
	return out, nil
}
