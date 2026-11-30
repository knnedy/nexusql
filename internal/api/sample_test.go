package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/api"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/session"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestSampleOpensTheBookshop(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore()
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
