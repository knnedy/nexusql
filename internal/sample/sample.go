// Package sample builds the made-up bookshop people can explore without a database of their own.
package sample

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/seed"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

//go:embed bookshop.sql
var schemaSQL string

// RowsPerTable is enough to browse and small enough to build in a moment.
const RowsPerTable = 40

// URI is the SQLite connection string for a file path, with forward slashes on every OS.
func URI(path string) string {
	return "sqlite:///" + strings.TrimPrefix(filepath.ToSlash(path), "/")
}

// Build writes the seeded bookshop to path. It builds in a side file and renames it,
// so a failed build leaves no half-made sample behind.
func Build(ctx context.Context, path string) (err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("sample folder: %w", err)
	}
	part := path + ".part"
	clean := func() {
		for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
			_ = os.Remove(part + suffix)
		}
	}
	clean()
	defer func() {
		if err != nil {
			clean()
		}
	}()

	conn, err := db.Connect(ctx, URI(part), db.Options{CreateFile: true})
	if err != nil {
		return err
	}
	if err := fill(ctx, conn); err != nil {
		conn.Close()
		return err
	}
	conn.Close() // before the rename: Windows will not move an open file
	return os.Rename(part, path)
}

func fill(ctx context.Context, conn *db.Connection) error {
	stmts := sqlscan.Split(schemaSQL, conn.Impl.Syntax())
	if _, err := conn.Impl.ExecuteScript(ctx, stmts, db.ScriptOptions{}); err != nil {
		return fmt.Errorf("sample schema: %w", err)
	}
	schema, err := conn.Impl.IntrospectSchema(ctx, conn.Impl.DefaultSchema())
	if err != nil {
		return err
	}
	if _, err := seed.Run(ctx, conn.Impl, schema, seed.Options{RowsPerTable: RowsPerTable, NullChance: 0.1}); err != nil {
		return fmt.Errorf("sample rows: %w", err)
	}
	return nil
}
