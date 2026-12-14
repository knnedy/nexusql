package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/knnedy/nexusql/internal/studio"
)

// Config carries build- and run-time settings the API needs.
type Config struct {
	IsDev   bool
	Version string
	// App lets the page update and quit NexusQL; nil offers neither (exposed, development).
	App App
}

type handler struct {
	studio  *studio.Service
	version string
	app     App
}

// Router returns the JSON API; mount it under /api.
func Router(svc *studio.Service, cfg Config) *chi.Mux {
	h := &handler{
		studio:  svc,
		version: cfg.Version,
		app:     cfg.App,
	}

	r := chi.NewRouter()
	r.Use(middleware.NoCache)

	if cfg.IsDev {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   []string{"http://localhost:3000", "http://127.0.0.1:3000"},
			AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
			AllowedHeaders:   []string{"Content-Type"},
			AllowCredentials: false,
			MaxAge:           300,
		}))
	}

	// Health
	r.Get("/health", h.handleHealth)

	// NexusQL itself
	r.Get("/app", h.handleApp)
	if cfg.App != nil {
		r.Post("/app/update", h.handleAppUpdate)
		r.Post("/app/quit", h.handleAppQuit)
		r.Put("/app/checks", h.handleAppChecks)
	}

	// Connection lifecycle
	r.Post("/connect", h.handleConnect)
	r.Post("/disconnect", h.handleDisconnect)
	r.Post("/sample", h.handleSample)
	r.Get("/connection/read-only", h.handleGetReadOnly)
	r.Put("/connection/read-only", h.handleSetReadOnly)

	// Schema
	r.Get("/schema", h.handleSchema)
	r.Get("/schema/row-counts", h.handleRowCounts)
	r.Get("/schemas", h.handleSchemas)
	r.Put("/schemas/active", h.handleSetSchema)

	r.Get("/tables/{tableName}/ddl", h.handleTableDDL)
	r.Get("/schema/editing", h.handleEditing)
	r.Post("/schema/tables/preview", h.handleCreateTable)
	r.Post("/schema/tables", h.handleCreateTable)
	r.Get("/schema/tables/{tableName}/editing", h.handleTableEditing)
	r.Post("/schema/tables/{tableName}/changes/preview", h.handleChanges)
	r.Post("/schema/tables/{tableName}/changes", h.handleChanges)
	r.Post("/schema/tables/{tableName}/drop/preview", h.handleDropTable)
	r.Post("/schema/tables/{tableName}/drop", h.handleDropTable)

	// Rows
	r.Get("/rows/{tableName}", h.handleRows)
	r.Get("/rows/{tableName}/count", h.handleRowCount)
	r.Patch("/rows/{tableName}", h.handleUpdateRow)
	r.Post("/rows/{tableName}", h.handleInsertRow)
	r.Post("/rows/{tableName}/delete", h.handleDeleteRows)
	r.Post("/rows/{tableName}/import/preview", h.handlePreviewImport)
	r.Post("/rows/{tableName}/import", h.handleImport)

	// SQL console
	r.Post("/query", h.handleQuery)
	r.Post("/explain", h.handleExplain)

	// Seed data
	r.Post("/seed", h.handleSeed)
	r.Post("/seed/sample", h.handleSeedSample)
	r.Get("/seed/plan", h.handleSeedPlan)

	// Schema export
	r.Get("/export", h.handleExportFormats)
	r.Get("/export/{format}", h.handleExport)
	r.Get("/dump", h.handleDump)

	// Projects
	r.Get("/projects", h.handleListProjects)
	r.Post("/projects", h.handleCreateProject)
	r.Patch("/projects/{id}", h.handleRenameProject)
	r.Delete("/projects/{id}", h.handleDeleteProject)
	r.Patch("/projects/{id}/opened", h.handleTouchProject)
	r.Get("/projects/{id}/compare", h.handleCompare)
	r.Get("/projects/{id}/compare/rows", h.handleCompareRows)
	r.Get("/projects/{id}/match/rows", h.handleMatchRows)
	r.Post("/projects/{id}/match/rows", h.handleMatchRows)
	r.Get("/projects/{id}/migration", h.handleMigration)
	r.Get("/projects/{id}/match", h.handleMatch)
	r.Post("/projects/{id}/match", h.handleMatch)
	r.Get("/projects/{id}/queries", h.handleListQueries)
	r.Post("/projects/{id}/queries", h.handleSaveQuery)
	r.Put("/projects/{id}/queries/{queryID}", h.handleSaveQuery)
	r.Delete("/projects/{id}/queries/{queryID}", h.handleDeleteQuery)
	r.Get("/projects/{id}/snapshots", h.handleListSnapshots)
	r.Post("/projects/{id}/snapshots", h.handleTakeSnapshot)
	r.Delete("/projects/{id}/snapshots/{snapID}", h.handleDeleteSnapshot)
	r.Get("/projects/{id}/snapshots/{snapID}/compare", h.handleCompareSnapshot)
	r.Get("/projects/{id}/snapshots/{snapID}/match", h.handleMatchSnapshot)
	r.Get("/projects/{id}/snapshots/{snapID}/migration", h.handleMigrationSnapshot)
	r.Post("/projects/{id}/snapshots/{snapID}/match", h.handleMatchSnapshot)

	return r
}
