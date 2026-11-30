package api_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/api"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/session"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestSampleOpensTheBookshop(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	sess := session.NewStore()
	t.Cleanup(sess.Clear)
	h := api.Router(studio.New(sess, proj, studio.Config{SampleDir: t.TempDir()}), api.Config{})

	w := call(h, "POST", "/sample", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"provider":"sqlite"`) || !strings.Contains(w.Body.String(), `"projectId":"`) {
		t.Fatalf("POST /sample: %d %s", w.Code, w.Body)
	}
	if w := call(h, "GET", "/schema", ""); !strings.Contains(w.Body.String(), `"name":"book_genres"`) {
		t.Fatalf("schema after opening the sample: %d %s", w.Code, w.Body)
	}
}

func TestSampleSaysWhyItIsOff(t *testing.T) {
	w := call(newAPI(t), "POST", "/sample", "")
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "no sample") {
		t.Fatalf("POST /sample with no sample folder: %d %s", w.Code, w.Body)
	}
}

func TestMissingSQLiteFileNamesTheDatabasesBesideIt(t *testing.T) {
	h := newAPI(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "shop.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"uri":"sqlite://%s","name":"typo"}`, filepath.ToSlash(filepath.Join(dir, "shpo.db")))
	w := call(h, "POST", "/connect", body)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"reason":"file"`) || !strings.Contains(w.Body.String(), `"nearby":["shop.db"]`) {
		t.Fatalf("POST /connect to a missing file: %d %s", w.Code, w.Body)
	}
}
