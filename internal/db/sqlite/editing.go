package sqlite

import "github.com/knnedy/nexusql/internal/db"

// INTEGER PRIMARY KEY is the rowid, numbered without AUTOINCREMENT. ADD COLUMN cannot be
// UNIQUE, default to the time, reference with a default, or be NOT NULL without one.
var editing = db.EditDialect{
	Types: map[db.ColumnKind]string{
		db.KindText: "TEXT", db.KindShortText: "VARCHAR(255)", db.KindInteger: "INTEGER", db.KindBigInteger: "BIGINT",
		db.KindAutoNumber: "INTEGER", db.KindDecimal: "NUMERIC(12,2)",
		db.KindBoolean: "BOOLEAN", db.KindDate: "DATE", db.KindDateTime: "DATETIME", db.KindJSON: "JSON", db.KindUUID: "UUID",
	},
	True: "1", False: "0",
	Add: db.AddRules{RequiredNeedsDefault: true},
	// OwnReference: a FOREIGN KEY line blocks the drop; an inline REFERENCES, which looks the same, doesn't.
	Drop:             db.DropRules{Unique: true, Indexed: true, OwnReference: true, Checked: true},
	TransactionalDDL: true,
}

func (p *provider) Editing() db.EditDialect { return editing }
