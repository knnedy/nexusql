package postgres

import (
	"strings"
	"testing"
)

// tgtype values as Postgres stores them: bit 0 is FOR EACH ROW.
func TestTriggerType(t *testing.T) {
	for typ, want := range map[int16]string{
		1 | 2 | 16:     "BEFORE UPDATE",
		1 | 4 | 8:      "AFTER INSERT DELETE",
		1 | 64 | 4:     "INSTEAD OF INSERT",
		32:             "AFTER TRUNCATE",
		2 | 4 | 16 | 8: "BEFORE INSERT UPDATE DELETE",
	} {
		timing, events := triggerType(typ)
		if got := timing + " " + strings.Join(events, " "); got != want {
			t.Errorf("tgtype %d: %q, want %q", typ, got, want)
		}
	}
}
