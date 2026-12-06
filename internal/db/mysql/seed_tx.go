package mysql

import (
	"context"
	"fmt"

	"github.com/knnedy/nexusql/internal/db"
)

func (p *provider) BeginSeedTx(ctx context.Context) (db.SeedTx, error) {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin seed transaction: %w", err)
	}
	return &db.SQLSeedTx{
		Tx: tx, QuoteTable: p.QuoteTable, Quote: quoteIdent, Arg: editArg,
		EmptyRow: "() VALUES ()", // no RETURNING: LAST_INSERT_ID reports the auto value
	}, nil
}

func (p *provider) QuoteIdentifier(name string) string {
	return quoteIdent(name)
}

// QuoteTable names the table's database too, so tables of another database are reached.
func (p *provider) QuoteTable(t db.Table) string {
	if t.Schema == "" {
		return quoteIdent(t.Name)
	}
	return quoteIdent(t.Schema) + "." + quoteIdent(t.Name)
}
