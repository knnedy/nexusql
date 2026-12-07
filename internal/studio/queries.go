package studio

import (
	"errors"

	"github.com/knnedy/nexusql/internal/projects"
)

// SavedQueries lists a project's saved queries by name.
func (s *Service) SavedQueries(projectID string) ([]projects.SavedQuery, error) {
	if _, err := s.projects.Get(projectID); err != nil {
		return nil, classifyProjectErr(err)
	}
	return s.cfg.Queries.List(projectID), nil
}

// SaveQuery adds a saved query to a project (empty id) or changes one.
func (s *Service) SaveQuery(projectID, id, name, sql string) (projects.SavedQuery, error) {
	if _, err := s.projects.Get(projectID); err != nil {
		return projects.SavedQuery{}, classifyProjectErr(err)
	}
	q, err := s.cfg.Queries.Save(projectID, id, name, sql)
	return q, classifyQueryErr(err)
}

// DeleteQuery removes one saved query.
func (s *Service) DeleteQuery(projectID, id string) error {
	return classifyQueryErr(s.cfg.Queries.Delete(projectID, id))
}

func classifyQueryErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, projects.ErrQueryNotFound):
		return classed{ErrNotFound, err}
	case errors.Is(err, projects.ErrQueryExists), errors.Is(err, projects.ErrNewerQueries):
		return classed{ErrConflict, err}
	case errors.Is(err, projects.ErrInvalidQuery):
		return invalid(err)
	default:
		return err
	}
}
