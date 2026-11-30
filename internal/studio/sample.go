package studio

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/knnedy/nexusql/internal/sample"
)

// SampleName is the sample's project name until the user renames it.
const SampleName = "Sample bookshop"

// OpenSample connects to the sample bookshop, building it on first use. Later calls
// reopen the same file and project, whatever the project is now called.
func (s *Service) OpenSample(ctx context.Context) (ConnectResult, error) {
	switch {
	case s.cfg.SampleDir == "" || s.cfg.Files.NoFiles:
		return ConnectResult{}, classed{ErrConflict, errors.New("this server opens no SQLite files, so it has no sample")}
	case s.cfg.Files.FileRoot != "":
		return ConnectResult{}, classed{ErrConflict, errors.New("this server only opens SQLite files in its -sqlite-dir folder, so it has no sample")}
	}
	path := filepath.Join(s.cfg.SampleDir, "bookshop.db")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := sample.Build(ctx, path); err != nil {
			return ConnectResult{}, err
		}
	}
	uri := sample.URI(path)
	for _, p := range s.projects.List() {
		if p.URI == uri {
			return s.OpenProject(ctx, p.ID)
		}
	}
	return s.Connect(ctx, uri, SampleName)
}
