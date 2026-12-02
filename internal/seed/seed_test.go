package seed

import (
	"testing"
	"time"

	"github.com/knnedy/nexusql/internal/db"
)

func TestSeededDatesLookCurrent(t *testing.T) {
	now := time.Now()
	parse := func(f db.Field, v string) time.Time {
		for _, layout := range []string{"2006-01-02 15:04:05-07:00", "2006-01-02 15:04:05", "2006-01-02"} {
			if d, err := time.Parse(layout, v); err == nil {
				return d
			}
		}
		t.Fatalf("%s: unparseable %q", f.Name, v)
		return time.Time{}
	}
	recent := []db.Field{
		{Name: "created_at", Type: db.FieldTypeTimestamp},
		{Name: "placed_at", Type: db.FieldTypeTimestamptz},
		{Name: "published", Type: db.FieldTypeDate},
	}
	for _, f := range recent {
		for range 200 {
			d := parse(f, GenerateFakeValue(f, nil))
			if d.Before(now.AddDate(-3, 0, -1)) || d.After(now.Add(24*time.Hour)) {
				t.Fatalf("%s = %s, want within the last 3 years", f.Name, d)
			}
		}
	}
	for _, name := range []string{"born", "birth_date", "dob", "date_of_birth"} {
		f := db.Field{Name: name, Type: db.FieldTypeDate}
		for range 200 {
			d := parse(f, GenerateFakeValue(f, nil))
			if d.After(now.AddDate(-18, 0, 1)) || d.Before(now.AddDate(-80, 0, -1)) {
				t.Fatalf("%s = %s, want 18 to 80 years ago", name, d)
			}
		}
	}
}
