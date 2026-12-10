package studio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/projects"
)

// Snapshots are project projectID's schema snapshots, newest first.
func (s *Service) Snapshots(projectID string) ([]projects.Snapshot, error) {
	if _, err := s.projects.Get(projectID); err != nil {
		return nil, classifyProjectErr(err)
	}
	return s.cfg.Snapshots.List(projectID), nil
}

// TakeSnapshot saves the schema the open project shows now under name; no rows.
func (s *Service) TakeSnapshot(ctx context.Context, projectID, name string) (projects.Snapshot, error) {
	conn, err := s.openProject(projectID)
	if err != nil {
		return projects.Snapshot{}, err
	}
	sch, err := s.Schema(ctx, "")
	if err != nil {
		return projects.Snapshot{}, err
	}
	shown, err := s.schemas.shown(ctx, conn)
	if err != nil {
		return projects.Snapshot{}, err
	}
	raw, err := json.Marshal(sch)
	if err != nil {
		return projects.Snapshot{}, err
	}
	snap, err := s.cfg.Snapshots.Save(projectID, name, shown, string(conn.Kind), len(sch.Tables), len(sch.Views), raw)
	return snap, classifySnapshotErr(err)
}

// DeleteSnapshot removes one of project projectID's snapshots.
func (s *Service) DeleteSnapshot(projectID, id string) error {
	return classifySnapshotErr(s.cfg.Snapshots.Delete(projectID, id))
}

// CompareSnapshot diffs the open schema now against snapshot id of it.
func (s *Service) CompareSnapshot(ctx context.Context, projectID, id string) (Comparison, error) {
	th, err := s.readSnapshot(ctx, projectID, id)
	if err != nil {
		return Comparison{}, err
	}
	return s.compare(ctx, th)
}

// MigrationSnapshot writes the SQL that goes back to snapshot id, and the SQL that undoes it.
func (s *Service) MigrationSnapshot(ctx context.Context, projectID, id string) (Migration, error) {
	th, err := s.readSnapshot(ctx, projectID, id)
	if err != nil {
		return Migration{}, err
	}
	return s.migration(ctx, th)
}

// MatchSnapshot writes, or runs as MatchWith does, the SQL that puts the open schema back as
// snapshot id has it.
func (s *Service) MatchSnapshot(ctx context.Context, projectID, id string, run bool, expect string) (Matching, error) {
	th, err := s.readSnapshot(ctx, projectID, id)
	if err != nil {
		return Matching{}, err
	}
	return s.match(ctx, th, run, expect)
}

// openProject is the connection open now, when it is project projectID's.
func (s *Service) openProject(projectID string) (*db.Connection, error) {
	p, err := s.projects.Get(projectID)
	if err != nil {
		return nil, classifyProjectErr(err)
	}
	conn, err := s.conn()
	if err != nil {
		return nil, err
	}
	if p.URI != conn.URI {
		return nil, classed{ErrConflict, fmt.Errorf("%s isn't the project open now", p.Name)}
	}
	return conn, nil
}

// readSnapshot is snapshot id as the other side of a comparison, when it was taken of the
// schema the open project shows.
func (s *Service) readSnapshot(ctx context.Context, projectID, id string) (thereSide, error) {
	conn, err := s.openProject(projectID)
	if err != nil {
		return thereSide{}, err
	}
	meta, raw, err := s.cfg.Snapshots.Get(projectID, id)
	if err != nil {
		return thereSide{}, classifySnapshotErr(err)
	}
	shown, err := s.schemas.shown(ctx, conn)
	if err != nil {
		return thereSide{}, err
	}
	if meta.Schema != shown {
		return thereSide{}, invalid(fmt.Errorf("%s was taken of %s; switch to %s to compare with it", meta.Name, meta.Schema, meta.Schema))
	}
	var sch db.Schema
	if err := json.Unmarshal(raw, &sch); err != nil {
		return thereSide{}, fmt.Errorf("read snapshot %s: %w", meta.Name, err)
	}
	return thereSide{project: ComparedProject{ID: meta.ID, Name: meta.Name, Provider: db.ProviderKind(meta.Provider)}, name: meta.Schema, schema: &sch}, nil
}

func classifySnapshotErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, projects.ErrSnapshotNotFound):
		return classed{ErrNotFound, err}
	case errors.Is(err, projects.ErrSnapshotExists), errors.Is(err, projects.ErrNewerSnapshot):
		return classed{ErrConflict, err}
	case errors.Is(err, projects.ErrInvalidSnapshot):
		return invalid(err)
	default:
		return err
	}
}
