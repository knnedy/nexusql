package db

import "testing"

func TestIsUserTable(t *testing.T) {
	for name, want := range map[string]bool{
		"users": true, "migrations": true, // too common a name to assume a tool's
		"_prisma_migrations": false, "goose_db_version": false,
		"typeorm_metadata": false, // where TypeORM records generated columns
	} {
		if got := IsUserTable(name); got != want {
			t.Errorf("IsUserTable(%q) = %v, want %v", name, got, want)
		}
	}
}
