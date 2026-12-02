package studio

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/knnedy/nexusql/internal/sample"
)

// OpenFile connects to the SQLite file at path, as `nexusql ./app.db` asks. It reuses the
// file's project, or saves one named after the file; a missing file is an error, never created.
func (s *Service) OpenFile(ctx context.Context, path string) (ConnectResult, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ConnectResult{}, err
	}
	uri := sample.URI(abs)
	taken := map[string]bool{}
	for _, p := range s.projects.List() {
		if p.URI == uri {
			return s.OpenProject(ctx, p.ID)
		}
		taken[p.Name] = true
	}
	base := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
	name := base
	for i := 2; taken[name]; i++ {
		name = fmt.Sprintf("%s %d", base, i)
	}
	return s.Connect(ctx, uri, name)
}
