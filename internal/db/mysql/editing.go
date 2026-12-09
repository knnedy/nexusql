package mysql

import "github.com/knnedy/nexusql/internal/db"

// TEXT and JSON take only (expression) defaults; booleans are tinyint(1).
var editing = db.EditDialect{
	Types: map[db.ColumnKind]string{
		db.KindText: "text", db.KindShortText: "varchar(255)", db.KindInteger: "int", db.KindBigInteger: "bigint",
		db.KindAutoNumber: "bigint AUTO_INCREMENT", db.KindDecimal: "decimal(12,2)",
		db.KindBoolean: "boolean", db.KindDate: "date", db.KindDateTime: "datetime", db.KindJSON: "json", db.KindUUID: "char(36)",
	},
	True: "TRUE", False: "FALSE", BackslashEscapes: true,
	ParenDefaults: map[db.ColumnKind]bool{db.KindText: true, db.KindJSON: true},
	Add:           db.AddRules{Unique: true, SeparateForeignKey: true, ReferenceDefault: true, TimeDefault: true},
	Change: db.ChangeRules{Columns: true, WholeColumn: true, DropForeignKey: "FOREIGN KEY", DropIndexOn: true, DropUniqueConstraint: "INDEX",
		DropPrimaryKey: true, SwapPrimaryKey: true, DropCheck: "CONSTRAINT"},
	// DDL commits on its own, so a script of changes stops part way.
	Drop: db.DropRules{OwnReference: true, Checked: true},
}

func (p *provider) Editing() db.EditDialect { return editing }
