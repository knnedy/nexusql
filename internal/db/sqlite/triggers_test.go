package sqlite

import "testing"

func TestTriggerShape(t *testing.T) {
	for sql, want := range map[string][2]string{
		`CREATE TRIGGER t AFTER INSERT ON x BEGIN SELECT 1; END`:                             {"AFTER", "INSERT"},
		`create temp trigger if not exists "a b" instead of delete on v begin select 1; end`: {"INSTEAD OF", "DELETE"},
		`CREATE TRIGGER main.t UPDATE OF n ON x BEGIN SELECT 1; END`:                         {"BEFORE", "UPDATE"},
		`CREATE TRIGGER [after] BEFORE DELETE ON x BEGIN SELECT 1; END`:                      {"BEFORE", "DELETE"},
	} {
		if timing, event := triggerShape(sql); timing != want[0] || event != want[1] {
			t.Errorf("%s: %s %s, want %s %s", sql, timing, event, want[0], want[1])
		}
	}
}
