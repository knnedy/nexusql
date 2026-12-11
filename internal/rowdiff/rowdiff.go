// Package rowdiff pairs the rows of two databases' tables by key and says which differ.
package rowdiff

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/knnedy/nexusql/internal/db"
)

// Reader reads a table's rows a page at a time.
type Reader interface {
	FetchRows(ctx context.Context, req db.RowsRequest) ([]string, []map[string]any, error)
	CountRows(ctx context.Context, req db.RowsRequest) (int64, error)
}

// Side is one database and its schema.
type Side struct {
	Rows   Reader
	Schema *db.Schema
}

// Options bound the work: tables over Read rows on either side are left out, and a table
// with over Listed differences is counted, not listed.
type Options struct {
	Read   int64
	Listed int
}

// Counts are a table's differences.
type Counts struct {
	Changed   int `json:"changed"`
	OnlyHere  int `json:"onlyHere"`
	OnlyThere int `json:"onlyThere"`
}

// Changed is a row both sides have with other values; Here and There follow Table.Columns.
type Changed struct {
	Here    []any    `json:"here"`
	There   []any    `json:"there"`
	Differs []string `json:"differs"`
}

// Table is how one table's rows compare. Rows hold values in Columns order.
type Table struct {
	Name        string    `json:"name"`
	Key         []string  `json:"key"`
	Columns     []string  `json:"columns"`
	NotCompared []string  `json:"notCompared"` // on one side only, or computed
	HereRows    int64     `json:"hereRows"`
	ThereRows   int64     `json:"thereRows"`
	LeftOut     string    `json:"leftOut,omitempty"` // why it was not compared
	Counts      Counts    `json:"counts"`
	TooMany     bool      `json:"tooMany,omitempty"` // counted, not listed
	Changed     []Changed `json:"changed"`
	OnlyHere    [][]any   `json:"onlyHere"`
	OnlyThere   [][]any   `json:"onlyThere"`
}

// Compare pairs the rows of every table both schemas have, in here's order.
func Compare(ctx context.Context, here, there Side, opts Options) ([]Table, error) {
	var out []Table
	for _, h := range here.Schema.Tables {
		th, ok := there.Schema.Table(h.Name)
		if !ok {
			continue
		}
		t, err := table(ctx, here.Rows, there.Rows, h, th, opts)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", h.Name, err)
		}
		out = append(out, t)
	}
	return out, nil
}

func table(ctx context.Context, hr, tr Reader, h, th db.Table, opts Options) (Table, error) {
	t := Table{Name: h.Name}
	var fields []db.Field
	for _, f := range h.Fields {
		if tf, ok := th.Field(f.Name); ok && f.Generated == nil && tf.Generated == nil {
			fields = append(fields, f)
			t.Columns = append(t.Columns, f.Name)
		} else {
			t.NotCompared = append(t.NotCompared, f.Name)
		}
	}
	for _, f := range th.Fields {
		if _, ok := h.Field(f.Name); !ok {
			t.NotCompared = append(t.NotCompared, f.Name)
		}
	}
	key, order, why := pairing(h, th, t.Columns)
	if why != "" {
		t.LeftOut = why
		return t, nil
	}
	t.Key = key
	var err error
	if t.HereRows, err = hr.CountRows(ctx, db.RowsRequest{Table: h}); err != nil {
		return t, err
	}
	if t.ThereRows, err = tr.CountRows(ctx, db.RowsRequest{Table: th}); err != nil {
		return t, err
	}
	if most := max(t.HereRows, t.ThereRows); most > opts.Read {
		t.LeftOut = fmt.Sprintf("%d rows, more than the %d Compare reads per table", most, opts.Read)
		return t, nil
	}

	keyAt := make([]int, len(key))
	for i, k := range key {
		keyAt[i] = slices.Index(t.Columns, k)
	}
	read := func(r Reader, tb db.Table, fn func(vals []any, texts []string)) error {
		return scan(ctx, r, tb, order, func(row map[string]any) {
			vals := make([]any, len(fields))
			texts := make([]string, len(fields))
			for i, f := range fields {
				vals[i] = row[f.Name]
				texts[i] = text(vals[i])
			}
			fn(vals, texts)
		})
	}
	keyOf := func(texts []string) string {
		parts := make([]string, len(keyAt))
		for i, at := range keyAt {
			parts[i] = texts[at]
		}
		return strings.Join(parts, "\x00\x1f")
	}

	// There's rows as key -> hash; what is left after here's pass is there's alone.
	thereHash := map[string]uint64{}
	if err := read(tr, th, func(_ []any, texts []string) { thereHash[keyOf(texts)] = hash(texts) }); err != nil {
		return t, err
	}
	changedAt := map[string]int{}
	listing := true
	note := func() {
		if listing && t.Counts.Changed+t.Counts.OnlyHere+t.Counts.OnlyThere > opts.Listed {
			listing, t.TooMany = false, true
			t.Changed, t.OnlyHere, t.OnlyThere = nil, nil, nil
		}
	}
	err = read(hr, h, func(vals []any, texts []string) {
		k := keyOf(texts)
		sum, ok := thereHash[k]
		switch {
		case !ok:
			t.Counts.OnlyHere++
			if listing {
				t.OnlyHere = append(t.OnlyHere, vals)
			}
		case sum != hash(texts):
			t.Counts.Changed++
			if listing {
				changedAt[k] = len(t.Changed)
				t.Changed = append(t.Changed, Changed{Here: vals})
			}
		}
		delete(thereHash, k)
		note()
	})
	if err != nil {
		return t, err
	}
	t.Counts.OnlyThere = len(thereHash)
	note()
	if !listing || (len(changedAt) == 0 && len(thereHash) == 0) {
		return t, nil
	}
	// A second read of there keeps the values of the rows that differ.
	err = read(tr, th, func(vals []any, texts []string) {
		k := keyOf(texts)
		if i, ok := changedAt[k]; ok {
			c := &t.Changed[i]
			c.There = vals
			for j, name := range t.Columns {
				if text(c.Here[j]) != texts[j] {
					c.Differs = append(c.Differs, name)
				}
			}
		} else if _, ok := thereHash[k]; ok {
			t.OnlyThere = append(t.OnlyThere, vals)
		}
	})
	return t, err
}

// pairing picks the key rows pair by: the primary key, else a one-column unique key that is
// required; both sides must have it and compare its columns. order sorts the reads by it.
func pairing(h, th db.Table, columns []string) (key []string, order *db.Field, why string) {
	var pk, thPK []string
	for _, f := range h.Fields {
		if f.IsPrimaryKey {
			pk = append(pk, f.Name)
		}
	}
	for _, f := range th.Fields {
		if f.IsPrimaryKey {
			thPK = append(thPK, f.Name)
		}
	}
	if len(pk) > 0 {
		if !slices.Equal(pk, thPK) {
			return nil, nil, fmt.Sprintf("its primary key is %s here and %s there", names(pk), names(thPK))
		}
		for _, k := range pk {
			if !slices.Contains(columns, k) {
				return nil, nil, fmt.Sprintf("its key %s is not on both sides", k)
			}
		}
		return pk, nil, ""
	}
	for _, u := range h.UniqueKeys {
		if len(u.Columns) != 1 || !slices.Contains(columns, u.Columns[0]) {
			continue
		}
		f, _ := h.Field(u.Columns[0])
		thUnique := slices.ContainsFunc(th.UniqueKeys, func(k db.UniqueKey) bool { return slices.Equal(k.Columns, u.Columns) })
		if !f.Nullable && thUnique {
			return u.Columns, &f, ""
		}
	}
	return nil, nil, "no primary key to pair its rows by"
}

func names(cols []string) string {
	if len(cols) == 0 {
		return "none"
	}
	return "(" + strings.Join(cols, ", ") + ")"
}

const page = 1000

// scan reads every row of t in key order (order, else the primary key), a page at a time.
func scan(ctx context.Context, r Reader, t db.Table, order *db.Field, fn func(map[string]any)) error {
	req := db.RowsRequest{Table: t, Limit: page, Sort: order}
	for {
		_, rows, err := r.FetchRows(ctx, req)
		if err != nil {
			return err
		}
		for _, row := range rows {
			fn(row)
		}
		if len(rows) < req.Limit {
			return nil
		}
		if after, ok := db.Cursor(req.OrderFields(), rows[len(rows)-1]); ok {
			req.After = after
		} else {
			req.Offset += len(rows)
		}
	}
}

// text is v as plain text, the same for the same value whatever the driver gave; NULL is
// apart from every string.
func text(v any) string {
	switch x := v.(type) {
	case nil:
		return "\x00"
	case string:
		return x
	case []byte:
		return `\x` + hex.EncodeToString(x)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(x)
	case float32:
		return strconv.FormatFloat(float64(x), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case time.Time:
		return x.UTC().Format(time.RFC3339Nano)
	case map[string]any, []any:
		b, _ := json.Marshal(x) // maps marshal with sorted keys
		return string(b)
	}
	return fmt.Sprint(v)
}

func hash(texts []string) uint64 {
	h := fnv.New64a()
	for _, s := range texts {
		h.Write([]byte(s))
		h.Write([]byte{0, 0x1e})
	}
	return h.Sum64()
}
