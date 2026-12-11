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
	Drop:  db.DropRules{OwnReference: true, Checked: true},
	Plans: db.PlanRules{Measure: true, Statistics: "ANALYZE TABLE %s"},
	// Keys and time zone go back to what they were, as mysqldump does.
	Dump: db.DumpRules{
		Begin: []string{"SET @nexusql_keys = @@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS = 0", "SET @nexusql_zone = @@time_zone, time_zone = '+00:00'"},
		End:   []string{"SET FOREIGN_KEY_CHECKS = @nexusql_keys", "SET time_zone = @nexusql_zone"},
		Bytes: "X'%s'", Instant: "2006-01-02 15:04:05.999999",
	},
}

func (p *provider) Editing() db.EditDialect { return editing }
