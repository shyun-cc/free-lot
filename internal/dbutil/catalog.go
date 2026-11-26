package dbutil

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type Catalog struct {
	name       string
	columns    []string
	projection string
}

func Table(name string, columns ...string) Catalog {
	fields := []string{"'id', id", "'lotId', lot_id"}
	for _, column := range columns {
		parts := strings.Split(column, "_")
		for i := 1; i < len(parts); i++ {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
		fields = append(fields, fmt.Sprintf("'%s', %s", strings.Join(parts, ""), column))
	}
	return Catalog{name, columns, "jsonb_build_object(" + strings.Join(fields, ", ") + ")"}
}

func (c Catalog) List(ctx context.Context, db Queryer, lot string) (json.RawMessage, error) {
	return JSON(ctx, db, "SELECT (SELECT COALESCE(jsonb_agg("+c.projection+" ORDER BY id), '[]') FROM "+
		c.name+" WHERE lot_id = lots.id) FROM parking_lots lots WHERE lots.id = $1", lot)
}

func (c Catalog) Get(ctx context.Context, db Queryer, lot, id string) (json.RawMessage, error) {
	return JSON(ctx, db, "SELECT "+c.projection+" FROM "+c.name+" WHERE lot_id = $1 AND id = $2", lot, id)
}

func (c Catalog) Delete(ctx context.Context, db Queryer, lot, id string) (json.RawMessage, error) {
	return JSON(ctx, db, "DELETE FROM "+c.name+" WHERE lot_id = $1 AND id = $2 RETURNING "+c.projection, lot, id)
}

func (c Catalog) Save(ctx context.Context, db Queryer, lot, id string, values ...any) (json.RawMessage, error) {
	args := []any{lot}
	if id == "" {
		params := []string{"$1"}
		for i := range values {
			params = append(params, fmt.Sprintf("$%d", i+2))
		}
		return JSON(ctx, db, "INSERT INTO "+c.name+" (lot_id, "+strings.Join(c.columns, ", ")+") VALUES ("+
			strings.Join(params, ", ")+") RETURNING "+c.projection, append(args, values...)...)
	}
	assignments := make([]string, len(c.columns))
	for i, column := range c.columns {
		assignments[i] = fmt.Sprintf("%s = $%d", column, i+3)
	}
	return JSON(ctx, db, "UPDATE "+c.name+" SET "+strings.Join(assignments, ", ")+
		" WHERE lot_id = $1 AND id = $2 RETURNING "+c.projection, append(append(args, id), values...)...)
}
