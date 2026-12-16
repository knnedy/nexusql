# HANDOFF

Working log. Stages 1–2 were on `refactor/architecture`, merged (fast-forward) into main
at `5a18329` and pushed 2026-11-21. Stage 3 (`feat/stage-3`) was fast-forwarded into main
at `f101328` and pushed 2026-11-25. The UI rebuild is on `feat/ui-rebuild` (from main,
2026-11-26; not pushed). Updated with every commit.

## UI rebuild (current work, `feat/ui-rebuild`)

User 2026-11-26: the UI is "mid tier, nothing eye catching"; wants a complete rebuild,
page by page, with Canvas vs Explorer reimagined and the export sidebar/drawer redone.
Branches are named after the work, not "stage N".

Critique (impeccable, single-context, screenshots in
~/.claude/projects/-home-kenny-code-projects-nexusql/d18-harness/ui/): 20/40. P1: canvas
and explorer are two apps (two shells; console/seed only on canvas; mode switcher always
highlights Explorer because trailingSlash makes the path /studio/canvas/); type below
11px and text-tertiary #606060 failing contrast in dark (2.5-3.0:1), coral text 4.3:1 on
dark panels; exports hidden behind an unlabelled sidebar icon, ~400px drawer clips code,
no grouping/scope/wrap. P2: console and seed are modals; permanent empty inspector,
crowded floating header, sparse projects page. Code: 166 arbitrary font sizes (12
values, 9-16px), raw red/indigo/amber/blue outside tokens.

Decisions (user): one workspace with views (left schema navigator; Diagram / Data /
Structure as views of the selected table; contextual inspector; SQL docked at the bottom
in every view; Ctrl/Cmd+K palette). Direction "Instrument" (calm precision, graphite and
paper neutrals, coral for action/selection only, teal for relationships only, dense,
readable type). Order: foundations, then layout, then screens. Comps approved by the user
before any screen is coded. Skills: impeccable (direction/critique/audit/polish),
emil-design-eng (motion), web-design-guidelines (review). (hallmark removed 2026-12-01: never used, 7 MB.)

Plan:
- A. Foundations: 1 PRODUCT.md (done, user interview 2026-11-26); 2 direction comps
  (static mockups of the workspace on a real 16-table schema, both themes; user picks);
  3 DESIGN.md + tokens (11/12px type floor, contrast-checked text, semantic state colours,
  spacing/radius/motion); 4 component primitives (button, input, select, tabs, badge,
  panel, dialog, menu, tooltip, kbd, toast, skeleton, empty state).
- B. Workspace: 5 shell (top bar with project switcher + status, navigator, views,
  inspector, SQL dock; view and table in the URL); 6 command palette + keyboard map.
- C. Screens: 7 home (projects + connect); 8 diagram (absorbs the canvas rework:
  clusters, zoomed-out level of detail, pan speed, square packing, inspector overlap);
  9 data; 10 structure/inspector; 11 SQL dock; 12 export view (formats grouped, wide
  preview, wrap, scope, visible copy/download, per-table copy-as); 13 seed flow.
- D. Finish: 14 states + a11y + keyboard + 1024px; 15 motion/polish, re-run critique
  (target 32/40+).
- Progress: step 2 done 2026-11-26. Three comps in .impeccable/mocks/ (gitignored):
  workspace-instrument.html (7.5/10, sidebar disliked), workspace-v2.html (no sidebar,
  teal top bar; user: "i think i need a sidebar for tables"), workspace-v3.html = chosen:
  v2 plus a tables sidebar (filter, "Linked to <table>" with direction + key column,
  grouped tables with row-count bars, Ctrl+B collapse), top bar "neutral" (teal bar
  rejected: clashed). Use the user's own icon (web/src/app/icon.png, favicon.ico).
  Step 3 done: DESIGN.md (root), .impeccable/design.json, direction contract in
  .impeccable/surfaces/web-src-app-studio.md, new tokens in globals.css (own block,
  --nx-* raw vars; classes bg-panel, text-fg, text-body, rounded-card, shadow-float...).
  Legacy tokens untouched (27 bg-coral + text-white would fail contrast on the new dark
  coral); remove them when the last screen has moved over.
  Step 4 in progress: primitives in web/src/shared/ui (Button/IconButton, Tabs/TabPanel,
  FilterChip/Badge, Kbd, Input, FloatCard/Skeleton, EmptyState; cx in shared/lib).
  html is back to 16px (body keeps 14px so legacy text is unchanged; legacy rem spacing
  grew 14%, e2e green). Use canonical Tailwind classes (gap-2.5, h-7.5, origin-(--x)),
  arbitrary values only where no canonical class exists (user preference). Gallery at /dev/primitives under
  `pnpm dev` only (page.dev.tsx + pageExtensions; absent from the shipped build).
  Overlays on @base-ui/react 1.9 (user chose it 2026-11-26): Menu/MenuContent/MenuItem/
  MenuGroup/MenuSeparator, Select, Dialog/DialogContent, Tooltip(+Provider), Toast
  (ToastProvider + useToast). IconButton carries its own tooltip. Shared popup look and
  motion in shared/ui/popup.ts. Step 4 done; providers get mounted in the shell (step 5).
  Step 5 split (user: commit regularly): 5a workspace frame (done): /studio/ renders
  features/workspace (top bar with project menu, connection status, Read-only/Read-write,
  theme; tables sidebar with filter, "Linked to <table>" (direction + key columns), all
  tables A-Z, collapse; Diagram/Data tabs). URL holds view and table (plus the data
  params); the diagram follows ?table= and pans to it. /studio/canvas and /studio/explorer
  redirect. e2e: helpers reload after setup SQL (the workspace loads the schema first).
  5b (done): canvas sidebar and export drawer gone. Export is a workspace view
  (?view=export&format=id; formats grouped Diagrams / SQL / ORMs and types / Other);
  Auto-layout and Save as PNG sit on the diagram; SQL console and Seed data are in the
  tables sidebar footer (the console modal stays until 5c).
  5c (done): SQL console is a dock under the stage (features/console SqlDock; Ctrl+J
  toggles; collapsed bar keeps the last query and its summary; History is a Menu; the
  read-only toggle left the console since the top bar owns it). Prism colours in
  globals.css (.sql-code) on --nx tokens.
  5d-1 (done): relationship trail in the context bar (workspace/lib/trail.ts: back along
  it, onward by a link drops what came after, anything else starts over; follows ?table=).
  5d-2 (done): canvas InspectorPanel replaced by a floating DetailsCard (facts, links
  both ways that select, columns, keys and checks, Show DDL, Open data; relationships
  show both ends). Details toggle in the context bar on the diagram. linkedTables moved
  to shared/lib. Minimap moved bottom-left. Step 5 done.
  Step 6 (done): Ctrl+K search panel (workspace/lib/search.ts ranks exact, prefix, word
  start, substring, keywords; tables before columns; columns need a query), search box
  in the top bar, shortcuts in lib/shortcuts.ts (Ctrl/Cmd K, B, J; / unless typing).
  No open/close motion on the panel: keyboard-driven.
  Step 7 (done): shared AppBar (components/app-bar.tsx), ThemeButton and ProviderMark in
  shared/ui, LocalNotes (honest storage note). Connect: provider tiles, URI detection
  and validation in connect/lib/connection-form.ts, SQLite create-only-when-asked kept,
  recent projects, examples on first run. Projects: filter (/), provider counts, hover
  Diagram/Data, menu Rename/Delete (delete confirms in a Dialog), helpers in
  projects/lib/project-list.ts. DESIGN.md gained Display 24px for these page titles only.
  Top bar logo renders at 44px (icon.png has 17% padding).
  Step 9 (done): data view rebuilt on the comp. Toolbar holds search, filter chips, the
  Filter popover (Base UI Popover), row count, Columns (MenuCheckboxItem), refresh, CSV,
  and the save bar while edits are pending. Headers show type, PK and FK target; FK cells
  in relation colour with a go-to arrow; enums as dots; size= in the URL. No "+ Row":
  the backend has no insert yet. Column resize is mouse-only.
  Known: a table chosen from outside is centred in the whole stage, partly under the
  card; fix with the diagram work (step 8). Row counts in the sidebar need server
  estimates (pg reltuples, MySQL TABLE_ROWS, SQLite count): own commit. Groups wait for
  diagram clustering (step 8); the comp's group names were invented.
  Step 8 (comp .impeccable/mocks/diagram.html approved after one revision; split 8a-8c).
  8a done: canvas/lib/groups.ts groups tables by FK links (deterministic Louvain,
  CASCADE keys weigh 1.5, groups under 3 tables fold into the group they link to most,
  "Not linked" last), named after the most-linked table; hub links excluded. Each group is
  its own ELK layered graph (direction LEFT, FK ports west / targets east, so a table sits
  right of what it points to); groups pack with rectpacking (aspect 1.6) in an order that
  keeps linked groups adjacent; unlinked tables rectpack. Regions are groupNode nodes
  behind tables (pointer-events none). Lines between groups (cross) and into hubs hide
  behind chips until either end is in focus. Card per DESIGN.md (34px header, 26px rows,
  rounded-card); new --radius-region token; old React Flow handle/edge CSS overrides
  removed (they moved handles to the wrong side). e2e selects .react-flow__node-tableNode.
  Fit area vs the old layout: 400 tables 11.0k x 11.4k (was 14.5k x 18.2k).
  8b done: level of detail by zoom (lib/overview.ts detailAt): full >= 0.75, keys >= 0.3,
  blocks below. Keys card = the comp's 168px card scaled to the 240 box (lib/card.ts,
  sizes moved there); the layout reserves max(full, keys) height. Lines use ELK routes
  only at full detail, else smooth steps between key rows (updateNodeInternals on switch).
  GroupOverlay (ViewportPortal, above nodes): group name pills at constant screen size
  (inside the 64px band while cards show text), dashed connector per linked group pair
  with an "N links" chip (keys tier only); routeLinks drops connectors that would cross a
  third group. Hub/cross chips stay buttons in keys cards. fitView padding 8%. Two canvas
  e2e tests run at 2560x1600 so the schema fits above blocks detail; new e2e for zoom
  detail (mutation-checked).
  fix(workspace): the top bar rendered the sessionStorage project name/provider during
  hydration (dev server only: the static export suspends the workspace); now gated on
  shared/hooks/use-mounted.ts (theme button uses it too). Verified on the dev overlay.
  First view (user 2026-11-27: only groups at first glance looks broken; then on Quizify,
  keys-only at 0.55 on the corner read as "zoomed out"): overview.ts firstView. Up to 50
  tables (FIT_ALL_ABOVE) the whole schema shows only if it fits with full cards (>= 0.75);
  else 100% centred on the largest linked group's most-linked table (its name), header
  kept below the toolbar. Above 50 it fits whole (map). Runs once, replaces fitView prop.
  Checked on the user's Quizify schema (SQLite copy): opens on users; groups users 10,
  quizzes 6, questions 4.
  Columns capped at 3 tables per layer (ELK COFFMAN_GRAHAM layerBound 3): a table many
  point at (Quizify users, 9 children) made a 608x2332 tower; now 1232x1034.
  Opening view (user: "can't see most of the architecture" at 100% on one table): the
  farthest full-card zoom (0.75) framing the largest group: the whole group if it fits,
  else its top-left corner when the main table shows whole from there, else centred on
  that table; never pans past the schema's edges.
  Then (user: Quizify "looks good at 44%", zoom in for detail): opens on the WHOLE schema
  down to the keys level (0.3); only below that frames the largest group. The readout is
  relative: the opening view reads 100% (zoomLabel).
  A table already in the URL (?table=) when the diagram opens is lit but not flown to
  (openedOnRef); it zoomed to real 100% (219%) after every reload.
  Real cause of the user's 219% (dev only): setViewport ran before React Flow's zoom
  handler existed (StrictMode remount), was dropped, view stayed at 0,0 zoom 1. Now waits
  for viewportInitialized and retries a call that resolves false. Prod e2e can't see it;
  verified on next dev via d18-harness/dev.config.ts + quizify-dev.spec.ts (old: 220%). React Flow attribution kept (they ask
  non-Pro users to), top centre, styled as a quiet caption, excluded from PNG.
  8c done: a table chosen elsewhere is centred left of the details card at full detail
  (overview.ts centreBeside, CARD_SPACE 328, reduced motion = no animation). Card focus
  from the focus store (cardFocus: selected coral ring, linked relation border, faded
  50%; regions with no lit table fade); data-focus on the card frame for tests. Controls
  are one row beside the minimap: zoom %, Fit schema, Auto-layout, Save as PNG (top-left
  icon toolbar removed); minimap marks the selection in accent. Guidelines review fixes:
  chip focus ring, zoom readout not live, translate="no" on names, reduced-motion fades.
  Old 8c plan line follows for reference: centre the selected table
  left of the details card, light neighbours and dim the rest, restyle minimap/controls
  (zoom %, Fit schema), then web-design-guidelines review of the diagram.
  fix(studio): migration-tool tables (db.IsUserTable: goose_db_version, schema_migrations,
  flyway, prisma, sqlx) are dropped at studio introspection (studio/schema.go introspect),
  so sidebar, diagram, data, search, seed and rows never see them; console SQL still can.
- Gate per step: screenshots both themes, impeccable detect on live pages,
  web-design-guidelines review, e2e updated in the same commit. Encrypted credentials
  move to their own branch after the rebuild.

## Current stage

Stage 3 (approved 2026-11-22), on `feat/stage-3`, pushed to origin at `ae94c59`
(2026-11-24). Groups A, B, C done and summarized. Group D done (D16-D18); summary given
2026-11-24. Group E done (E19-E20); summary given 2026-11-25. Group F done (F21: stay on eslint 9).
Stage 3 summary given 2026-11-25. User approved the close-out: two fixes (inspector keys,
same-named tables on the canvas), then fast-forward main, push, switch to main until Stage 4. STOP and summarize after each letter group before starting the next. Test seams: dbtest conformance, export goldens + real-tool
checks, studio.Service, HTTP API, vitest pure modules; Playwright for C14-15 and D17.

- A. Introspection (each fact also reaches Prisma/Drizzle):
  1 referential actions; 2 PG identity ALWAYS/BY DEFAULT + SQLite AUTOINCREMENT (parse
  sqlite_master SQL); 3 non-unique indexes (@@index, index()); 4 PG/MySQL CHECK IN ->
  Field.Allowed (MySQL 8.0.16+; medium confidence).
- B. Exports: 5 format registry + /api/export/{format}, UI lists formats; 6 SQL DDL
  (round-trip: run on a fresh DB, introspect, compare; replaces canvas lib/ddl.ts);
  7 DBML (@dbml/core); 8 Mermaid ER (parser in Node, medium confidence); 9 Kysely
  (Database interface, tsc; user: keep it, too popular to drop); 10 TypeORM (tsc);
  11 SQLAlchemy 2.0 (venv, configure_mappers, CreateTable); 12 GORM (compiled, AutoMigrate
  round trip). Order changed by the user: TypeORM round trip, then 12, then 11.
  JPA/EF Core later (JDK/.NET in CI); Django has inspectdb; Rails/Laravel models list no
  columns.
- C. Explorer: 13 react-table 9; 14 column filters (typed, validated, parameterized);
  15 keyset paging when sorted by a key, count in its own request.
- D. Canvas: 16 xyflow 13 (smart-edge is a dependency no code imports: drop it, not
  upgrade it); 17 large schemas (visible-only render, ELK in a worker). Also in 17: the export drawer warns when a
  Mermaid diagram exceeds mermaid's limits (50,000 characters or 500 relationships, per
  mermaid 12.3.0's maxTextSize/maxEdges), since GitHub and other viewers then show an
  error; it suggests the canvas PNG or DBML instead.
  18 (user 2026-11-23) readable layout for many tables: no table overlaps another, edges
  route around tables (never under one) with as few crossings as possible. Today ELK
  computes orthogonal routes but they are discarded; edges draw a handle-to-handle smooth
  step that ignores tables, and node heights are guessed constants. Plan: draw ELK's
  routed sections (fall back to smooth step only for edges of a table the user dragged,
  until re-layout); tune ELK (layer-sweep crossing minimisation at higher thoroughness,
  Brandes-Koepf/network-simplex placement, model order, edge spacing); pack disconnected
  groups and lone tables into a near-square area instead of one long strip; lay out with
  the real rendered node sizes. Gate: a vitest layout check on generated schemas (about
  30, 150 and 400 tables, real-world FK fan-in): zero node overlaps, zero edge segments
  through a table that is not an endpoint, crossing count recorded and lower than today's
  baseline, layout time bounded.
- E. 19 CALL/FETCH show rows; 20 explicit "create new SQLite database", else mode=rw.
- F. 21 eslint 10 if eslint-config-next supports it, else record why.

Stage 2 record follows.

Stage 2: reliability, correctness, security (approved). Plan: 17 steps A–F; decisions:
`-expose` + access token; read-only toggle enforced by the DB. Test seams confirmed:
db.Provider suite, studio.Service, HTTP API (httptest), pure Go modules.

## Done

- docs(adr): ADRs 0001-0006 recording the target layout, layering, exporter
  registry, embedded UI package and web feature split. HANDOFF.md created.
- chore(build): go.mod tidied (direct deps no longer `// indirect`); docs say
  Go 1.26+ and Node 20.9+.
- refactor(ui): frontend embed moved to `internal/ui` (`ui.Handler()`), with a committed
  `dist/.gitkeep`, so `go build ./...` works on a fresh clone; it serves a 503
  "frontend not built" page when no UI is embedded. The goreleaser `dist/` ignore is now
  root-anchored (it was hiding `internal/ui/dist`).
- chore(web): `pnpm typecheck` script (`tsc --noEmit`).
- chore(build): Makefile split: `go-build` is Go-only; new `test`, `vet`, `web-check`,
  `check`. Goreleaser calls `make web-build`; goreleaser pinned `~> v2`; pnpm pinned
  via `packageManager` (12.18.0).
- ci: PR/main workflow: gofmt, vet, test, Go-only build; pnpm typecheck, lint, build.
- chore(deps): Go modules bumped (lipgloss 2.1.1, gofakeit 7.18.10, chi 5.5.0, mysql
  1.10.2, pgx 5.13.0, modernc sqlite 1.62.0). SQLite API smoke test passed.
- ci: Actions moved to Node 24 majors (checkout/setup-go/setup-node v7,
  goreleaser-action v7, pnpm/action-setup v6); force-Node24 env removed.
- chore(deps): web minor/patch: next + eslint-config-next 16.4.6, react 19.3.1, TanStack
  Query 5.108, tailwind 4.3.5, zustand 5.1, shiki 4.6, lucide 1.77, react-icons 5.7.
  html-to-image kept at exact 1.11.11.
- chore(deps): elkjs 0.12.1; canvas layout options verified on a sample FK graph.
- chore(deps): @types/node ^22 to match the CI Node version.
- refactor(seed): seeding moved from `internal/db` to `internal/seed` (`seed.Run`,
  `seed.Options`, `seed.Result`); `db.SeedTx` stays in db. SQLite seed smoke test passed.
- refactor(db): `db.Exporter` registry (`RegisterExporter`/`ExporterFor`); each dialect
  registers in init(). `internal/api` imports no dialect package. Export output verified
  byte-identical to the previous commit on SQLite.
- refactor(server): `internal/server` builds the router/http.Server (`server.New`) and
  runs it with graceful shutdown (`server.Run`). main.go is flags + wiring only.
  `/api/health` reports the ldflags `Version` ("dev" locally) instead of "0.1.0".
- refactor(api): response helpers moved to `api/respond.go`; `h.activeConn(w)` replaces
  7 copies of the session lookup; all bodies decoded via `readJSON`. 401 path verified.
- refactor(studio): `internal/studio.Service` sits between api and db (ADR 0003). It owns
  the session and projects, sort-column validation and connect bookkeeping; errors carry
  a class (`ErrNoConnection/ErrInvalid/ErrNotFound/ErrConflict`) mapped once in
  `api.writeServiceError`. A 45-request battery matched the previous binary except one
  intended change: malformed body + no connection now returns 400 (was 401).
- refactor(web): `src/shared/` created: api client + query keys (`shared/api`), types,
  utils, `use-schema`/`use-debounced-value`, top-nav/provider-badge/theme-toggle.
  `app/icon.png` stays in app (Next metadata convention) and is imported as `@/app/icon.png`.
- refactor(web): component folders renamed to `_components`, except shared UI which moved
  from `shared/components` up to `src/components` (user decision). ADR 0006 updated.
- refactor(web): sessionStorage keys live only in `shared/lib/session-storage.ts`
  (`studioSession`); call-site fallbacks unchanged.
- refactor(web): `use-table-rows`/`use-row-lookup` moved to `shared/hooks`: console, seed
  and disconnect invalidate their caches, so they are shared data access, not Explorer
  internals (lint rule `prefer-query-options` requires keys from the factories).
- refactor(web): `features/console` (SQL console modal + use-run-query), `features/seed`
  (seed modal + use-seed), `features/export` (export preview drawer).
- refactor(web): `features/studio` (mode switcher, disconnect button, use-disconnect);
  studio store to `shared/store`, `use-projects` to `shared/hooks` (cross-feature).
- refactor(web): `features/canvas` (canvas-studio, components, canvas-utils, types);
  `app/studio/canvas/page.tsx` is a thin wrapper. Every feature has an `index.ts` entry
  point and cross-feature imports go through it (ADR 0006 amended).
- refactor(web): `features/explorer` (explorer-studio, grid/toolbar/table-list,
  use-update-row); `exportToCsv` split out of shared utils into `explorer/lib/csv.ts`.
- refactor(web): `features/connect` (connect-view, recent-projects, use-connect) and
  `features/projects` (projects-view). All routes are thin wrappers; `src/hooks` and
  `src/lib` are gone. `app/page.tsx` stays "use client" (connect entry exports a hook).
- docs: CONTRIBUTING project structure rewritten for the new layout; README lists the
  new make targets; preview images moved to `docs/assets/` (README + goreleaser updated).

### Stage 2

- test(db): `internal/db/dbtest` conformance suite (introspection, rows, lookup, update,
  query, seed, export) run on SQLite; `studio.Service` tests on real SQLite (no mocks).
  Mutation check: breaking DESC sort fails the suite.
- test(db): same suite on Postgres 17 and MySQL 8.4 via testcontainers-go
  (`//go:build integration`, `make test-integration`, CI `integration` job). All pass;
  warm run ~20s. One container per package, fresh database per test.
- test(web): vitest 5 + jsdom; tests colocated as `*.test.ts`. Covers studioSession,
  normalizeFieldType, formatRelativeTime, exportToCsv (27 tests). `pnpm test` runs in
  `make web-check` and CI. Web seams confirmed: pure modules, hooks + query cache,
  components (Testing Library), e2e (Playwright, lands with step 13).
- fix(server): loopback by default; non-loopback `-host` refused without `-expose`;
  exposed mode requires a per-run token (`?token=` → HttpOnly cookie, cookie, or Bearer).
  Host allowlist blocks DNS rebinding; Origin check blocks cross-site writes. ADR 0007.
  README usage block was stale (claimed default 0.0.0.0:8080); now the real `-h` output.
- fix(projects): API never returns connection URIs; projects carry a server-redacted
  `displayUri` (`db.RedactURI`). Saved projects reconnect with `{"projectId"}`
  (`studio.OpenProject`, also touches lastOpenedAt). Connect errors are redacted at the
  source plus a studio scrub. JSON bodies capped at 1 MiB (413). Credentials remain
  plaintext at rest in ~/.nexusql/projects.json (0600) until Stage 4.
- test(db): container setup shared as `dbtest.PostgresDB(t)` / `dbtest.MySQLDB(t)`
  (integration tag; one lazily started container per binary, reaped on exit), so
  studio can run on real Postgres/MySQL too.
- fix(studio): providers take resolved `db.Table`/`db.Field` (`db.RowsRequest`); studio
  resolves every client name against a per-connection schema cache (ADR 0008). Fixes the
  Postgres `%q` table quoting and all hardcoded `"public"`; that hardcode made MySQL
  sorting, seeding and the schema view see zero tables. Studio scenario now runs on all
  three dialects (`TestSQLite`, integration `TestPostgres`/`TestMySQL`).
- fix(db): row edits name the full primary key (`PATCH /rows/{t}` body
  `{key:{col:val}, column, value: string|null}`); partial/extra keys and PK-less tables
  are 400, no matching row is 404, `null` writes NULL. Fixes composite-PK edits that
  updated every row sharing a key prefix. MySQL DSN adds `clientFoundRows=true`, so
  unchanged-value edits no longer fail and console UPDATE counts matched rows like
  PG/SQLite. Web sends the full key (`features/explorer/lib/row-key.ts`); Set NULL UI and
  read-only PK-less tables in the grid land with step 13.
- fix(db): cell values use one JSON form on every dialect (ADR 0009, `db/wire.go`):
  unsafe ints and decimals as strings, NaN/Inf as strings (NaN used to break the whole
  response), naive timestamps without `Z`, dates as dates, JSON as JSON, binary as `\x`
  hex. `Values` fixture per harness. MySQL session `time_zone` pinned to UTC.
- test(api): TestUpdateRowBody ranged over a map, so case order was random and the
  final NULL check flaked; cases are now ordered. (2f5efc3 was committed while it failed.)
- fix(db): edits are coerced per column type: `\x` hex to binary, true/false to the
  dialect's boolean, MySQL TIMESTAMP from RFC 3339 (it rejects `Z`). Conformance test:
  saving every cell with its shown text round-trips to the same JSON; SQLite also
  asserts storage classes (`Values.Stored`), which exposed hex saved as text.
- chore(web): `vitest.config.mts` (Vite warned that ESM in a .ts config will break).
- fix(db): introspection. `Field.AutoGenerated` replaces the fake "AUTOINCREMENT" /
  "AUTO_INCREMENT" defaults (SQLite: only a lone `INTEGER PRIMARY KEY` aliases the rowid,
  and it is NOT NULL; Postgres: serial or identity). `Relation.SourceFields/TargetFields`
  hold every column pair; composite FKs are now reported on all dialects (MySQL/SQLite
  skipped them, Postgres returned a cross product). Postgres key flags read pg_constraint
  by table, so same-named constraints no longer cross-flag columns. Seeder and exporters
  skip composite relations until steps 16/17. Export diff vs before: only the invalid
  Drizzle `.default(AUTOINCREMENT)` (SQLite) and `.default(nextval(...)` (Postgres) gone.
  Canvas DDL preview moved to `features/canvas/lib/ddl.ts` (composite PK/FK lines).
- fix(studio): `studio.Config` bounds every statement (`-query-timeout`, default 30s;
  504 `ErrTimeout`), console rows capped at 1000 with `truncated` (no more appended
  `LIMIT 500`; providers stop scanning and cancel, so Postgres/MySQL do not drain the
  rest), connect timeout 10s (Postgres dial now honours the deadline; pgxpool dials in
  the background), DB pool closed after `Shutdown` drains requests (`server.Server`;
  `RegisterOnShutdown` hooks are async and raced), HTTP write
  timeout = query timeout + 15s. Console shows "first N rows · more not shown".
- fix(console): `internal/sqlscan` lexes console SQL per dialect (`Provider.Syntax`) and
  classifies each statement (unknown = write); confirmation if any statement may write
  (`WITH ... DELETE`, `SELECT 1; DROP`, `PRAGMA x = y` now caught; `SHOW`/`PRAGMA`/`VALUES`
  return rows). `Provider.ExecuteScript` runs a run's statements on one connection and
  closes it unless the run was plain reads (ADR 0010): transactions span statements,
  unfinished ones roll back, settings/temp tables no longer leak into the pool. In-memory
  SQLite keeps its connection (ROLLBACK only). `db.IsDestructiveQuery`/`IsSelectQuery`
  removed. Console shows RETURNING rows and "last of N statements"; API query results
  always carry `columns`/`rows` arrays.
- feat(console): read-only switch per connection (ADR 0011; `GET`/`PUT
  /api/connection/read-only`, console toolbar toggle). Enforced by the database inside the
  run's session: Postgres `BEGIN READ ONLY` + snapshot + tx-status check before each
  statement (console statements now use the extended protocol: one statement per
  message); MySQL session-level `SET SESSION TRANSACTION READ ONLY` (transaction-level
  let DDL through, verified); SQLite `query_only`. Studio refuses statements naming
  READ WRITE/`*_read_only`/`query_only`; edits and seeding return 409. Not persisted.
- test(web): Testing Library (component seam; `src/test/setup.ts`) and Playwright e2e
  (`web/e2e`, `make e2e`, CI job) driving the built binary on a temp SQLite file with
  a throwaway HOME. New dev deps pinned to releases at least two weeks old (jest-dom
  7.0.1 not 8.0.0, user-event 14.6.8, Playwright 1.65.0). First run locally:
  `cd web && pnpm exec playwright install chromium`.
- fix(explorer): Set NULL button (nullable columns) and NULL in enum/boolean pickers
  (enum "null" used to send ''); NULL vs '' shown apart (`null` / `empty`); unchanged
  commits record nothing (JSON cells were always "changed" via `[object Object]`); a
  failed save keeps its edit with the server's message on the cell and "N failed" in the
  toolbar (was silent); saved values stay until the batch refetch lands (no flash back),
  one invalidation per batch incl. lookups; grid says why it is read-only (no primary
  key / read-only connection). Boolean picker, tabular numerals, pretty JSON tooltip.
  API client errors show the server's message, not the JSON envelope (connect page too).
  `useReadOnly` moved to `shared/hooks`. Component tests + 4 Playwright explorer flows.
- fix(web): every query read from the connection is keyed `["connection", projectId, …]`
  (`shared/api/query-keys.ts`: `queryKeys`, `forgetConnection`). Connect and disconnect
  drop the whole scope: before, disconnect missed lookups/exports/read-only (prefix
  `["lookup"]` never matched `[["lookup"], …]`) and connect kept everything, so another
  project could show the old one's rows and Prisma/Drizzle export. A console write now
  invalidates the whole scope (DDL left the canvas and exports stale). No `.slice()` key
  prefixes left; export query moved to `shared/hooks/use-export.ts`; `useReadOnly` no
  longer needs always-refetch.
- fix(explorer): one RFC 4180 CSV builder (`shared/lib/csv.ts`) for the explorer download
  and the console copy (the console's own copy wrote JSON as `[object Object]`). Headers
  and cells quoted on comma/quote/CR/LF; text starting `= + - @ TAB CR` gets a `'` prefix
  (OWASP), except plain numbers so `-5` and bigint strings survive. Download has a UTF-8
  BOM for Excel.
- fix(seed): inserts are parameterized and converted like cell edits (`db.SeedTx.Insert`;
  `db.SQLSeedTx` serves SQLite/MySQL, pgx for Postgres): binary was stored as `\x` text
  and SQLite booleans as text. Each row runs in a savepoint; a row the database rejects
  (unique/check) is regenerated up to 5 times, then skipped and reported (`skipped`,
  `problems` in the API and seed modal) instead of aborting the whole seed.
  `Provider.EmptyInsertSQL` removed. Decimal fallback fits NUMERIC(5,2).
- fix(seed): foreign keys. Tables are ordered by `seed/plan.go`: a nullable self-reference,
  and one nullable key on each cycle, are inserted NULL and filled afterwards by
  `SeedTx.Update` (by primary key); a cycle with no nullable key fails naming its tables
  (was "cyclic foreign key dependency" for any cycle, self-loops aside). A required
  self-reference points at an earlier row, or the row itself. Composite keys take every
  column of one parent row. Keys are filled before primary keys are generated, so join
  tables (PK made of FKs) no longer get random ids that match no parent.
- fix(seed): SQLite `CHECK (col IN ('a', ...))` values are introspected as `Field.Allowed`
  (`sqlite/checks.go`; only that exact shape, column names case-insensitive) and the
  seeder picks from them; those columns were rejected on every row before. Postgres enum
  types and MySQL ENUM columns already seeded valid members; now pinned by the suite.
  Unique columns rely on the 5 retries (decided: no up-front dedupe). Grid and export do
  not use `allowed` yet (Stage 3 candidate: enum picker for SQLite).
- fix(db): fields carry `nativeType`, the declared type (`format_type` on Postgres,
  `COLUMN_TYPE` on MySQL, the declared type on SQLite), and `defaultValue` is a SQL
  expression on every dialect: MySQL reported string literals unquoted (`it's`) and
  expressions without their parentheses (`uuid()`), so the canvas DDL preview and the
  Drizzle export printed invalid defaults. Pinned by a `Columns` fixture per dialect.
- fix(export): `internal/export` builds one model (identifiers, keys, both sides of every
  relation, relation names, referenced unique sets) and renders Prisma 7 from it (ADR
  0012; amends 0004). `db.Exporter` now holds dialect facts only: provider, Prisma type +
  native attribute from `nativeType`, default classification (`db.ParseDefault`). Fixed:
  several `@id` → `@@id`, autoincrement only on auto ints, `@@map`/`@map` for names that
  are not identifiers, back-relations and named relations, second key into a table kept,
  composite FKs, `@unique` on referenced columns, enum values kept with `@map`, defaults
  (`now()`, literals, `dbgenerated`), `Unsupported(...)`, keyless tables `@@ignore`d,
  no datasource `url`. SQLite defaults regain the parentheses PRAGMA drops
  (`(datetime('now'))`). Goldens in `internal/db/<dialect>/testdata/` (`go test -update`);
  `tools/exportcheck` (pnpm, prisma 7.10.1, install scripts off) validates them:
  `make export-check`, CI `export` job.
- fix(export): Drizzle renders from the same model; dialects give module/builder facts
  and one builder call per column (`Exporter.Drizzle`, `DrizzleColumn`). Fixed: invalid
  const names (`order items`; consts never shadow imports or JS keywords), `sql` imported
  from `drizzle-orm`, typed `.references((): AnyPgColumn => ...)` so self-references and
  cycles type-check, composite keys and FKs in the table's extra config, `.unique()` on
  referenced columns, real lengths/precision/fsp/unsigned from `nativeType` (no invented
  varchar(255)), serial vs identity, enums (pgEnum declared once, mysqlEnum inline, SQLite
  `text({ enum })` from CHECK lists), JS defaults by column type else `sql\`...\``, bigint
  as JS bigint on PG/MySQL, SQLite dates kept as text (their storage), types with no
  builder (bytea, blob) as `customType` of the declared type. Non-rowid SQLite INT keys no
  longer autoincrement. `export.ts` goldens checked by tsc 5.9.3 + drizzle-orm 0.45.4.

### Stage 2 close-out (user approved: fix 4 backlog items, then merge to main and push)

- fix(sqlite): foreign keys enforced on every SQLite connection (`file:` URI with
  `_pragma=foreign_keys(1)`; the kept in-memory session gets `SQLSession.Reset`). Edits,
  console writes and seeding could orphan rows before. Existing violations are not
  re-checked; a console `PRAGMA foreign_keys = OFF` lasts one run (ADR 0010).
- fix(db): `Table.Unique` lists unique constraints and full unique indexes (not the
  primary key, partial, expression or INCLUDE parts): Postgres `pg_index`, MySQL
  `STATISTICS`, SQLite `index_list`/`index_info`. Exports used to mark a column unique
  only when a foreign key referenced it; `@@unique`/`unique().on` now come from the
  schema. Seeder left on retries: checking sets up front would insert and skip the same
  rows (only the message differs), so it was not added.
- fix(mysql): URI options reach the driver (`tls`, `charset`, `collation`, `timeout`,
  `readTimeout`, `writeTimeout`); before, every query option was dropped, so TLS-only
  servers could not connect. Other options are refused: the driver turns unknown ones
  into session variables, and `allowAllFiles` would let a server read local files.
  Credentials go onto `mysql.Config` (connector), never into a DSN string. The old
  backlog worry about special characters was unfounded (driver parses backwards);
  now pinned by a test. README lists the options.
- fix(sqlite): `-sqlite-dir` confines SQLite files to one directory (symlinks resolved;
  new files allowed inside it); exposed mode without it opens no files (in-memory only).
  While confined the console refuses `ATTACH` and `VACUUM INTO`, which reach other files.
  `db.Connect` takes `db.Options{FileRoot, NoFiles}` (dialects without local files ignore
  it). Changed plan: missing files are still created, because "connect to a new file and
  build it in the console" is a real flow (e2e and tests use it); an explicit "create new
  database" choice in the connect form is noted for Stage 3. ADR 0007 updated.

- feat(db): A1 referential actions. `Relation.OnDelete/OnUpdate` (`db.RefAction`, SQL
  keywords) from PG `confdeltype`/`confupdtype`, MySQL `REFERENTIAL_CONSTRAINTS`, SQLite
  `foreign_key_list`; unspecified reads NO ACTION on all three (MySQL too, verified).
  Prisma states actions that differ from its defaults (onDelete Restrict, or SetNull when
  optional; onUpdate Cascade), as `db pull` does, and never SetNull on a required
  relation (Prisma rejects it). Drizzle states non-NO ACTION ones. Fixtures gained
  CASCADE/SET NULL; goldens pass prisma validate and tsc (tsc rejects a bad action string).

- feat(db): A2 `Field.Identity` (ALWAYS / BY DEFAULT, PG `identity_generation`) and
  `Field.Monotonic` (SQLite AUTOINCREMENT, read from the CREATE TABLE words via sqlscan so
  strings, quoted names and comments don't count; sqlite_sequence lists a table only after
  an insert). Drizzle: generatedAlwaysAsIdentity vs ByDefault (ALWAYS used to export as
  BY DEFAULT), smallint identity no longer exported as integer, SQLite
  primaryKey({ autoIncrement: true }). Prisma unchanged (autoincrement() for all, as db pull).

- feat(db): A3 `Table.Indexes` (`db.Index{Name, Columns}`, by name): plain column
  indexes, read with the unique sets in one pass (`*/indexes.go`, was `unique.go`).
  Partial, expression and mixed expression indexes are left out (tested with
  `(c, (a + 1))`). MySQL lists its automatic foreign key indexes, as prisma db pull does.
  Prisma `@@index([...])` with `map:` unless the name is Prisma's default
  `{table}_{cols}_idx`; Drizzle `index('name').on(...)`.

- feat(db): A4 `Field.Allowed` on Postgres and MySQL. SQLite's CHECK tokenizer moved to
  `db.Tokenize`/`db.AllowedIn` (standard shapes: `col IN ('a', ...)`, `col = 'a'`; SQLite
  gained the `=` form). Each dialect strips its own syntax first (as with ParseDefault):
  Postgres prints IN as `= ANY (ARRAY[...])` with casts (`(v)::text`, `::character
  varying`, `::text[]`); MySQL 8.4 stores CHECK_CLAUSE with backslash-escaped quotes and
  charset introducers (`_utf8mb4\'x\'`), un-escaped only when no bare quote exists.
  Verified against Postgres 17 and MySQL 8.4 output; servers before MySQL 8.0.16 have no
  CHECK_CONSTRAINTS (error 1109) and report none.

- feat(export): B5 format registry. `export.Formats()`/`Lookup` (id, label, description,
  language, filename, renderer); studio `ExportFormats()` and `Export(ctx, id)` (unknown id
  is ErrNotFound, checked before the connection); `GET /api/export` and
  `GET /api/export/{format}` replace `/api/export/prisma|drizzle` (response field `target`
  renamed `format`). `api` reaches the type as `studio.ExportFormat` (ADR 0003). Web
  sidebar and preview drawer are built from the list (brand icon by id, file icon
  otherwise; unknown highlight language falls back to plain text). First export e2e test.
  ADR 0012 updated. Group A summarized to the user 2026-11-22; CHECK text for DDL approved.

- feat(db): B6a `Table.Checks` (`db.Check{Name, Expr}`), every CHECK constraint with the
  database's own expression text: Postgres `pg_get_expr(conbin)` (same query now also
  feeds Allowed), MySQL CHECK_CLAUSE un-escaped (`unescapeClause`), SQLite the source text
  between CHECK's parentheses (`db.Token` gained Pos/End offsets), named when written
  `CONSTRAINT name CHECK`. Input for the B6b DDL.

- feat(export): B6b SQL DDL (`export.SQL`, format `sql`, listed first). Enum types (PG),
  CREATE TABLE with column type clause from `Exporter.SQLColumnType` (PG serial/identity,
  MySQL AUTO_INCREMENT, SQLite declared type), NOT NULL, DEFAULT, inline single PK
  (+ AUTOINCREMENT), composite PK, the schema's own unique sets (`Table.DeclaredUnique`,
  not the ones added for Prisma), CHECKs, indexes, then foreign keys: inline on SQLite,
  ALTER TABLE ADD CONSTRAINT elsewhere (order and cycles never matter). Round-trip
  conformance test: run the DDL on a fresh database, introspect, compare whole schemas
  (only the database name and SQLite's positional FK names may differ). Fixtures gained
  CHECKs with a quoted literal (MySQL escaping round-trips).

- feat(canvas): B6c inspector DDL from the server. `export.TableSQL` (one table's CREATE
  TABLE, indexes, foreign keys; `sql.go` split into a `sqlWriter`, full export unchanged),
  studio `TableDDL` (table name validated against the schema; migration tables are
  ErrNotFound), `GET /api/tables/{table}/ddl`. Inspector uses `tableDdlQueryOptions`
  (key under schema, so console changes refresh it). Removed the client approximation
  `canvas/lib/ddl.ts` (+ its test: wrong types, invented identity, unknown references).
  e2e: inspector DDL tab.

- feat(export): B7 DBML (`export.DBML`, format `dbml`, highlighted as text: Shiki has no
  DBML grammar). Enums, tables with column settings (pk, increment, not null, unique,
  default), Indexes (composite pk/unique, named plain indexes), Checks, then Refs with
  delete/update actions (`-` for one-to-one). Names quoted unless bare and not a DBML
  keyword; types with spaces quoted. DBML backtick expressions have no escapes, so
  MySQL's backtick-quoted names in CHECKs/defaults become bare or double-quoted. Numeric
  string defaults ('-1'::integer) render as numbers. `tools/exportcheck` parses every
  export.dbml with @dbml/core 11.1.0 (exact; 12.x was under two weeks old).

- feat(export): B8 Mermaid ER (`export.Mermaid`, format `mermaid`, schema.mmd). Tables
  with columns and PK/FK/UK, one line per foreign key: `|o` when a key column is
  nullable, `o|` when the referencing columns are unique, `--` when they are part of its
  primary key (identifying), `..` otherwise. Rules confirmed against mermaid 12.3.0:
  attribute names allow no spaces or quotes (made safe, real name kept as the comment),
  types allow commas but not spaces (underscored), entity names may be quoted.
  `mermaid.parse` runs in Node without a DOM, so `tools/exportcheck` parses every
  export.mmd with it (mermaid 12.3.0, exact).

- feat(export): B9 Kysely (`export.Kysely`, format `kysely`, db.ts): kysely-codegen
  style. One interface per table (PascalCase, unique against helper and enum names),
  `DB` naming them; `Generated<>` for auto or defaulted columns, `GeneratedAlways<>` for
  identity ALWAYS; enums as string unions. `Exporter.KyselyType` gives the usual Node
  driver's types (medium confidence on driver defaults): node-postgres int8/numeric as
  strings (Int8, Numeric helpers), dates as Date (Timestamp), json as Json; mysql2
  decimal as string, bigint as number; better-sqlite3 by storage (dates text, booleans
  numbers). tsc checks it against kysely 0.29.8 and @types/node 22.20.5 (exact).
  README lists all formats.

- feat(export): B10 TypeORM (`export.TypeORM`, format `typeorm`, entities.ts). One class
  per table: Primary(Generated)Column (identity with generatedIdentity), Column with
  type/length/precision/scale/unsigned/enum/nullable/unique/default, @Unique/@Index/@Check,
  ManyToOne/OneToOne with JoinColumn (constraint names except on SQLite) and the inverse
  OneToMany; `Relation<>` avoids ESM decorator-metadata cycles. `Exporter.TypeORM` gives the
  hydrated TS type per dialect (probed on sql.js: SQLite numbers for bigint/decimal,
  datetime as Date; servers strings) and, on SQLite, an affinity-equivalent type when
  TypeORM rejects the declared one (char -> character). Found with the real tools:
  - keyless tables are skipped with a comment (TypeORM needs a primary column);
  - TypeORM 1 has no width/zerofill (dropped);
  - TypeORM writes string defaults as '${v}' unescaped on all drivers (read in source), so
    defaults containing a quote are emitted as raw SQL functions.
  Check: tsc with decorators,
  DataSource.buildMetadatas on pg/mysql2 (no connection), full sync into sql.js for SQLite
  (typeorm 1.1.2, reflect-metadata 0.2.2, pg 8.23.1, mysql2 3.24.6, sql.js 1.15.2, exact).

- refactor(export): SQL, DBML and Kysely writers append to their strings.Builder piece by
  piece instead of concatenating first (user's change; goldens unchanged).

- fix(export): TypeORM round trip. `make export-check` now also runs
  `TestConformance/Export` with `-exportcheck`: `tools/exportcheck/typeorm-sync.mjs`
  compiles the entities and runs TypeORM's synchronize on a fresh database (Postgres and
  MySQL containers, SQLite file via sql.js), which is introspected and compared with the
  original (keyless tables dropped). Harness gained `URI`/`Connect`; `lineDiff` is now an
  LCS diff. Fixed: MySQL tinyint(1) exports as TypeORM boolean (hydrates booleans);
  defaults a JS number would reformat (1.50) are raw SQL; SQLite expression defaults go
  without the outer parentheses (TypeORM writes DEFAULT (x)). Postgres recreates exactly
  bar spelling. Each harness's `Export.TypeORMLimits` lists what TypeORM cannot create,
  all confirmed in TypeORM 1.1.2's source:
  - MySQL: no CHECK constraints ("MySql does not support check constraints"); booleans
    as tinyint without (1) (no display widths, length rejected on boolean/tinyint).
  - SQLite: AUTOINCREMENT on every generated key; int key becomes INTEGER (rowid);
    key columns NOT NULL; lower-case types; char written as character; CHECK names.
  - Postgres: CURRENT_TIMESTAMP spelled now(), smallint default cast.
  CI export job now sets up Go.

- feat(export): B12 GORM (`export.GORM`, format `gorm`, models.go, gofmt'd via go/format).
  One struct per table with column tags (column, verbatim type, primaryKey, autoIncrement,
  not null, default, unique/uniqueIndex/index with priority, one check per field since
  GORM keeps one), belongs-to pointers and has-many slices, TableName methods, enums as
  string types with constants, and `Models()` in parents-first order for AutoMigrate.
  Checked by `tools/gormcheck` (own module: gorm v1.31.2, driver/postgres v1.6.3,
  driver/mysql v1.6.0, driver/sqlite v1.6.0 cgo; never in the root module or binary):
  the export test writes out/<dialect>/ and runs AutoMigrate on a fresh database, then
  compares. All three dialects recreate the schema. `Exporter.GORM` per dialect: PG and
  SQLite defaults in parentheses (GORM trims and requotes others), PG identity via the
  driver's `generated:identity [always]` (autoIncrement means serial; a type would be
  copied onto foreign keys), SQLite AUTOINCREMENT as the full column type, MySQL literal
  defaults as values (parentheses make expression defaults). Found with the round trip:
  GORM tries has-one before belongs-to, so a belongs-to whose key fields are named like
  the target's fields is left out (comment points to the has-many side); type names GORM
  treats as its own (int, time, ...) get a trailing space; tags with backticks use an
  interpreted string literal. GORM limits: foreign key names are GORM's own; CHECK names
  other than [\w-]+ become chk_<table>_<field>; Postgres enum types must exist first (the
  file header lists the CREATE TYPE statements); on MySQL a string default with a quote
  at either end becomes an expression default.

- feat(export): B11 SQLAlchemy (`export.SQLAlchemy`, format `sqlalchemy`, models.py):
  SQLAlchemy 2.0 declarative (`Mapped[...]`, `mapped_column`), a `Table` for keyless
  tables, `__table_args__` with UniqueConstraint/ForeignKeyConstraint (names except on
  SQLite, actions)/Index/CheckConstraint, Identity, server_default=text() with :name colons
  escaped, sqlite_autoincrement, relationships both ways (foreign_keys, remote_side for
  self-references, uselist=False for one-to-one), enums as shared Enum(..., name=).
  `Exporter.SQLAlchemy` per dialect gives the type that renders the native one exactly
  (MySQL tinyint(1) -> BOOLEAN, timestamps with precision/fsp), else a `Raw`
  UserDefinedType writes it verbatim; MySQL number defaults go as quoted literals, since
  SQLAlchemy parenthesises any default with a non-word character (read in its MySQL
  compiler). Checked by `tools/sqlacheck` (venv in tools/sqlacheck/.venv, made by
  `make export-check`; SQLAlchemy 2.0.57, psycopg 3.3.8, PyMySQL 1.2.3): import,
  configure_mappers, create_all on a fresh database, compare. All three dialects
  recreate the schema with no limits.

- test(export): the export fixture's `order items` gains `tag DEFAULT 'at :noon'` and
  `CHECK (tag <> ':x')` on every dialect, so all goldens cover a colon text() reads as a
  parameter. Without escaping, SQLAlchemy silently writes 'at NULL' (mutation-checked).

- docs(readme): what test-integration, e2e and export-check need beyond Go/Node/pnpm
  (Docker, Playwright Chromium, cgo compiler, python3-venv); none of it ships.

- feat(explorer): C13 @tanstack/react-table 9.3.1 (exact). `useTable` with explicit
  features registered once at module scope (visibility, sizing, then resizing, which needs
  sizing); `getCoreRowModel` gone; `ColumnDef`/`Row` take the feature type; no casts. The
  grid uses no row models (sorting/paging are server-side), so nothing else moved.
  Playwright gains hide-a-column and drag-to-resize tests (both fail with visibility
  state dropped or resizing off). All 10 e2e tests pass.

- fix(explorer): search escapes LIKE wildcards (`\`, `%`, `_`) on every dialect; before,
  searching `50%` or `a_b` matched unrelated rows. `db.LikeContains` builds the pattern
  with backslash as escape (Postgres/MySQL default, high confidence); SQLite has no
  default escape, so it adds `ESCAPE '\'` (high confidence). Conformance test on all
  three dialects; mutation-checked (unescaped backslash, missing ESCAPE). C14's
  `contains` / `starts with` reuse the escaping.

- feat(explorer): C14 column filters (user 2026-11-23: toolbar "Filters" popover +
  removable chips; typed core set). `db.RowsRequest.Filters`; one shared `db.Where`
  builder renders search (OR group, parenthesised) AND every filter, with each dialect
  giving only quoting, placeholders, its case-insensitive LIKE and its `editArg` (MySQL
  booleans as 1/0). studio resolves columns against the schema and allows ops per kind:
  text = != contains startsWith null; number/temporal = != < <= > >= null; boolean and
  choice (enum or CHECK IN) = != in null; JSON null only; other = != null. Numbers must
  parse, booleans be true/false, choices be allowed values; <= 20 filters, <= 100 in-values.
  API: `filters` query param, JSON [{column, op, values}]. UI: filters live in the URL;
  lib/filters.ts mirrors the server's kind rules (vitest). FK navigation is now an `=`
  filter (paged, sortable), replacing the frontend lookup hook; empty and error states
  say why. Tests: conformance on all three dialects (incl. PG enum, MySQL tinyint
  boolean, quote-laden value), studio validation, API parsing, Playwright (filter +
  reload + chip, is one of, FK). Mutation-checked at each seam.
  Open question for the group C stop: GET /api/rows/{t}/lookup and
  `Provider.FetchRowWhere` now have no caller; removing them is a structural cut.

- feat(explorer): C15 keyset paging, count in its own request. Every page order now ends
  with the primary key (same direction), fixing rows that tie on the sort column
  repeating or vanishing between pages (seen on SQLite). `RowsRequest.After` continues
  after the previous page's last (sort, pk...) values, expanded as a > ? OR (a = ? AND
  b > ?) so no dialect needs row values; Offset is ignored then. studio allows keyset
  only with a primary key, NOT NULL order columns, and types whose text compares exactly
  (integers, text, uuid, date); otherwise OFFSET (now deterministic). A malformed cursor
  is ErrInvalid; one the order cannot use is ignored. Rows fetches Limit+1 for HasMore
  and returns a Cursor only when another page follows. `Provider.FetchRows` no longer
  counts; `CountRows` and GET /api/rows/{t}/count (search + filters) do. Web: the cursor
  for page p is the cached page p-1's (TanStack cache), so a reload onto page 5 uses
  OFFSET; the count query is keyed without page/sort, so paging never recounts; Next
  follows hasMore. Tests: conformance on all three dialects (ties, cursors asc/desc,
  composite key, count), studio (cursor walk, eligibility, bad cursors, count), API,
  Playwright (cursor sent, reload offset, back). Mutation-checked at each seam.

- Group C summarized 2026-11-23. User: remove the lookup endpoint; fix canvas PNG export
  in dev; give each export format its official icon (before group D).
- refactor(rows): drop GET /api/rows/{t}/lookup, Service.LookupRows and
  Provider.FetchRowWhere, unused since FK navigation became an `=` filter (C14). Tests
  that read rows through it now use FetchRows/Rows with an `=` filter.

- fix(canvas): the PNG snapshot preview used next/image on a data: URL with no
  width/height, which Next rejects outside production ("missing required width"), so the
  export broke in `make dev` only. A plain <img> shows it (nothing to optimise). The
  bounds now come from useReactFlow().getNodesBounds, silencing React Flow's sub-flow
  warning. vitest component test (red on the old code); checked in a real `next dev` +
  binary run: snapshot renders, no console errors or warnings.

- feat(export): each export format shows its brand mark (sidebar and drawer header) from
  one FormatIcon. Simple Icons (react-icons/si) for Prisma, Drizzle, TypeORM, SQLAlchemy,
  Mermaid; SQL DDL takes the connected database's logo. Kysely (kysely-org/kysely, MIT)
  and DBML (holistics/dbml, Apache-2.0) redrawn one-colour from their repos' SVGs. GORM
  has no icon of its own (only an unlicensed wordmark favicon), so Go's logo stands in
  (user choice). vitest: every server format has a mark; screenshots checked both themes.
- chore: gitignore web/AGENTS.md, which `next dev` 16.4 writes on every run (user choice).

- D16 feat(canvas): @xyflow/react 13.0.2 (exact). Typecheck was clean as-is; behaviour
  changes handled: fitView padding numbers are pixels now, so 0.38 became "14%"; v13
  follows the OS colour scheme by default, so forceColorMode follows the app theme.
  Dropped @tisoap/react-flow-smart-edge (no code imported it). Screenshots v12 vs v13
  match in both themes with the OS set opposite to the app.

- D17a feat(export): the Mermaid drawer warns when the diagram passes Mermaid's default
  limits (maxTextSize 50,000 chars, maxEdges 500; high confidence these are Mermaid's
  defaults) and points to the canvas PNG or DBML. Counts -- and .. relationship lines.
  vitest at the drawer seam; five mutants all killed.

- D17b perf(canvas): ELK runs in a Web Worker (elk-api + lib/elk.worker.ts; no Worker,
  as in vitest, falls back to the lazy in-thread bundle); onlyRenderVisibleElements;
  table nodes drop their three backdrop blurs (backgrounds were 90-95% opaque already)
  and transition-all. Measured on generated SQLite schemas (scratch Playwright perf spec,
  CDP metrics + trace; headless rAF timing proved meaningless here, so frame rate is
  not measured): longest main-thread block at 400 tables 4-5 s -> 0.6-1.0 s, at 150
  1.4-4 s -> 0.3 s; pan main-thread per step at 400 tables ~81 -> ~45 ms; paint +
  composite per pan step ~15-25% lower without the blurs. Remaining pan cost is edges.

- fix(canvas): a foreign key that references a UNIQUE non-primary column left the whole
  canvas empty (ELK "Referenced shape does not exist": target ports existed only for
  PKs). Ports and target handles now exist for every referenced column. Found while
  starting D18. vitest (buildCanvasGraph) + e2e/canvas.spec.ts; both halves mutation-checked.

- D18a feat(canvas): edges follow ELK's orthogonal routes (lib/edge-path.ts: rounded
  bends, label at half length; falls back to smooth step when a dragged table's handles
  leave the route). Ports are FIXED_POS, zero-size, at the handle centres; table nodes
  render at exactly getNodeHeight (border always 1px, header 44, rows 34, pad 4; select
  no longer scales or drops the border). Auto-layout now also replaces the edges.
  Measured (vitest, src/test/layout-metrics.ts on the modular generator): edge segments
  under a table 70/667/1547 -> 0 at 30/150/400 tables, overlaps 0. Crossings 79/2085/
  18992 (modular fixture), about 90% from hub edges (next step). Relayout-edges mutant is
  equivalent (deterministic layout restores the same routes); others killed.
- D18 decision (user 2026-11-24): relations into heavily referenced tables become a chip
  on the FK row ("-> users"); their line shows on hover/select of either table; clicking
  the chip jumps to the hub; layout ignores those edges. Plus focus: hover/select dims
  unrelated edges. Only for larger schemas (threshold scales with size).

- D18b feat(canvas): hub relations as chips + focus. findHubs: schema >= 40 tables and
  >= max(10, 5% of tables) distinct referrers (self-references ignored). Hub edges leave
  the ELK graph (data.hub, no route); the FK row shows "-> users" (HubChip: centres the
  hub, keeps it in focus). lib/focus-store.ts (zustand): hovered ?? selected; edges in
  focus full opacity/2px, others 0.12; hub lines only while either end is in focus
  (smooth-step, no route). Crossings 2085 -> under 521 at 150, 18992 -> under 4748 at
  400 (asserted < 1/4); measured ~306 / ~1890. Six layout mutants and four UI mutants
  killed (e2e/canvas.spec.ts hub test).

- D18c feat(canvas): min zoom 0.2 -> 0.02 so the first view fits a 400-table schema
  (needs ~0.028; e2e red at 0.2 and 0.05, 353/400 on screen). Declaring node
  width/height was tried and not needed. Trade-off: panning the fitted 400-table
  overview renders everything (~75-130 ms main thread per step, noisy); hiding row text
  below 0.35 zoom gave no measurable gain and was reverted. The random hub-heavy harness
  schema still lays out as a tall strip; the modular fixture is near-square.

## Resume here (D18)

- Goal (user 2026-11-23): many tables laid out so nothing overlaps, edges route around
  tables, few crossings. Today: canvas-utils.ts runs ELK layered + ORTHOGONAL, but only
  node positions are used; relation-edge.tsx draws getSmoothStepPath handle to handle, so
  routes ignore tables. Node heights are constants (NODE_HEIGHT_BASE 44 + 34/row).
- First: a vitest layout metric on generated schemas (30/150/400 tables). ELK runs
  in-thread under vitest (no Worker), so buildCanvasGraph is the seam. Record baseline.
- Perf/visual harness (outside the repo, survives reboots):
  ~/.claude/projects/-home-kenny-code-projects-nexusql/d18-harness/. Build with
  `make build`, then from web/: `pnpm exec playwright test --config <harness>/shots.config.ts
  perf.spec.ts` (SIZES=150,400 SHOT_TAG=name; prints RESULT lines, writes screenshots).
  schema-gen.ts is the deterministic hub-heavy schema generator to reuse in vitest.
- Measuring caveats: headless rAF/frame timing is meaningless here (3 tables "50 ms");
  use CDP Performance metrics and trace Paint/RasterTask sums. Runs are noisy: repeat 3x.

- E19 fix(console): CALL, FETCH and EXECUTE are classified write + rows, so as the last
  statement they show their result set (PG INOUT/OUT parameters, cursor rows, prepared
  SELECTs; MySQL procedure result sets) instead of a count; they still need confirmation
  and close the connection. Executors unchanged. sqlscan unit + PG/MySQL integration
  tests (red first: FETCH 2 used to show "2 rows affected"); 3 mutants killed. ADR 0010
  updated.

- style: gofmt the E19 integration tests (a one-line struct type gofmt expands).

- E20 feat(connect): SQLite opens only existing files (mode=rw, plus a stat check with a
  clear "no SQLite database at ..." error); a "Create a new database file" checkbox (SQLite
  only) sends create:true -> Service.ConnectNew -> db.Options.CreateFile (mode=rwc, refuses
  an existing file). Postgres/MySQL return db.ErrCannotCreate. Saved projects never
  recreate a deleted file. Tests: sqlite (open/create/reopen-after-delete), studio
  ConnectNew, API create flag, e2e connect.spec; dbtest.SQLiteFile makes empty files for
  older tests. 7 mutants killed (incl. rw->rwc via the reopen test, UI create flag).

- F21 decision (2026-11-25, no code change): stay on eslint 9. eslint-config-next 16.4.6
  allows eslint >=9, but its eslint-plugin-react 7.37.5, -import 2.32.0 and -jsx-a11y
  6.10.2 (all latest) cap their eslint peer at ^9; typescript-eslint, react-hooks and the
  TanStack plugin allow ^10. A trial with eslint 10.15.0 linted clean and fired the same
  react/import/hooks/a11y rules as 9, but on unmet peers for no new checks. Revisit when
  those three plugins declare ^10 (check: pnpm view eslint-plugin-react peerDependencies).

- Close-out 1 fix(canvas): the inspector's Indexes tab lists what the server introspected
  (lib/table-keys.ts: PK, FKs with real constraint names, column pairs and non-default
  actions, unique sets, named indexes, CHECKs) instead of client-made pk_/fk_ names.
  SQLite FKs still show the server's placeholder name fk_<table>_<n>. vitest (6 mutants
  killed) + e2e in export.spec.ts (red on the old inspector).

- Close-out 2 fix(db): the "same-named tables collide on the canvas" item could not
  happen (only the default schema is introspected), but its real form did: PG keys into
  another schema and MySQL keys into another database came back as relations to a
  same-named local table (wrong line, wrong export reference, seeder picking wrong ids)
  or to a table not loaded. Relations now only target the introspected schema; the
  column keeps IsForeignKey. PG/MySQL integration tests (red first; 3 mutants killed).
  Also replaced MySQL introspectForeignKeys' stale comment (composites are supported).

## Canvas rework (user feedback 2026-11-25, do after group E/F or when the user asks)

The user checked the D18 canvas and was disappointed:
1. Table placement doesn't follow relationships: related tables are not near each other.
2. Zoomed out, tables lose legibility (min zoom 0.02 shows unreadable boxes).
D18's metrics (overlaps, edges under tables, crossings) passed but don't measure what
the user cares about. Next time: agree the target look with screenshots first. Ideas:
cluster related tables (modules) and lay out per cluster, then place clusters; a
zoomed-out level of detail with large table names (and cluster labels) instead of
shrunken full tables; judge on realistic schemas side by side with the user.

## Next 3 steps

RESUME HERE (user stopped 2026-11-29 after pushing): next is step 14, ~2-4h (unaudited).
Offered, awaiting a yes: audit first (every screen at 1024px, keyboard only, loading/empty/
error states), report findings and a firmer time before changing anything. README fix (port
is 7080, old screenshots) and diagram card row counts go with step 15.
STEP 14 AUDIT done 2026-11-30 (no app changes; harness d18-harness/audit*.spec.ts, shots +
findings.jsonl + sheet-a1..a4.png in d18-harness/audit/, axe-core 4.10.2 injected from scratch):
 1 DONE (skip link to the open tab, sr-only h1, main) workspace has no main landmark, h1 or skip link (38 Tab stops of sidebar before the view);
   structure-table header is a second banner
 2 DONE (sidebar skeleton, Structure skeleton, shared NoTables + Open the SQL console) loading shows as empty (sidebar "no tables yet", Tables 0); empty database: blank diagram,
   Data says "Pick a table", Structure shows a header-only table
 3 Export header at 1024: file name squeezed to nothing, Download button cut off
 4 details card at 1024 covers the diagram controls (Auto-layout, Save as PNG)
 5 keyboard: card Enter/Space DONE; data grid DONE (role=grid, roving tabindex, arrows/Home/End/Ctrl, Enter/F2 edit, focus back to cell; active cell via context, NOT column defs: flexRender remounts cells when defs change); column resize DONE (handle is a focusable separator, arrows 16px, Shift 64px).
 6 DONE (+ dark: now follows the app theme class; sidebar headings h2; axe clean both themes) dock result + seed sample scroll areas not focusable; light code theme comments/purple
   3.9-4.3:1 on sunk; Run key hint 3.7:1
 FIXED hydration mismatch on reload under next dev: sidebar loading used isLoading (false on the server, where sessionStorage has no project id, so the query is off); now isPending. Prod export has no SSR sidebar, so only the dev harness catches it: d18-harness/hydrate-dev.spec.ts with dev.config.ts. NOTE: dev.config serves d18-harness/webdev, a COPY: rsync -a --delete web/src/ webdev/src/ before using it.
 FIXED page scroll: sidebar row-count sr-only text hung below the window (nav now relative; e2e "a long table list scrolls inside the sidebar"). 3+4 DONE (diagram controls go icon-only under @4xl container; export header stacks name over counts, button says Download, aria-label keeps the file name).
 7 DONE (db.ConnectError reasons refused/host/timeout/auth/database; API sends reason; page shows title + hint, driver text under a toggle) connect error is the raw driver text, repeated, no next step
 8 History ring + seed result (focus Done, described) DONE; Clear undo DONE (toast with Undo; useToast takes an action, closes on use); STEP 14 COMPLETE; dock result
   table not virtualised (capped 1000; suggest leave)
Estimate 4-5.5h (grid keyboard ~1-1.5h of it). Awaiting user go-ahead/order.
STEP 15 (started 2026-11-30): README DONE (port 7080, new shots of a made-up bookshop schema,
harness d18-harness/readme.spec.ts; NOT the user's Quizify, README is public), diagram card
row counts DONE (user chose A: count right of header; full card "N rows" replaces "N columns";
400-table first render unchanged ~21s), then critique + polish.
CRITIQUE 2026-11-30 (31/40, .impeccable/critique/2026-11-30T13-11-31Z__web-src-app.md; shots
d18-harness/crit/, tour crit.spec.ts). User: fix all five + Ctrl+K shortcut list.
 1 DONE (comp .impeccable/mocks/polish-grid-regions.html approved): explorer/lib/column-width.ts;
   type base + header need (mono caption 7.2px/char), text/JSON share spare room up to 560;
   dragged widths kept per table (data-grid onColumnSizingChange); jsdom ResizeObserver stub
 2 DONE: regions read "Books · 8 tables" (user rejected "Around"; picked topic name from
   .impeccable/mocks/region-names.html; lib/region-label.ts asWords; "Not linked" kept), quiet
   text-body medium fg-muted beside cards, pill kept only as blocks (group-overlay)
 3 Projects connected row inset side bar DONE (removed; pill says Connected)
 4 DONE: seeded dates within the last 3 years; birth/born/dob 18-80 years back (seed.when)
 5 DONE: details card toggle is now "CREATE statement" + chevron (aria-expanded); section + copy renamed
 + DONE: ? and a "Keyboard shortcuts" action in Ctrl+K show a shortcut list inside the search panel
CRITIQUE FIXES COMPLETE. Large-schema e2e still fails on its own (first render >20s, PERF), pre-existing.
NEXT: step 15 done; then the pinned large-schema work (HANDOFF "PINNED").
LARGE SCHEMAS (started 2026-11-30): cause of the slow first render found and fixed: each card
called updateNodeInternals on its own when the opening view switched it to keys, so the canvas
re-rendered once per table (407 at 400). Now one batched call (RemeasureCards in table-node).
Kept, not dropped: a 44-column/35-key card is 1180px both ways, so no resize reports it (e2e).
First card now: 50 ~1.6s, 100 ~2.5-4s, 150 ~4-5s, 200 ~6.5s, 400 ~9-11s (was 3.5/5-7/8-13/20).
At 400 ~4.5s is ELK layout. Large-schema e2e passes again. Timing: d18-harness/sizes.spec.ts.
Decided (user, 2026-11-30): rest of PINNED closed. No neighbourhood view; the 400-table e2e
stays in the normal run as the guard; PRODUCT.md keeps "several hundred". LARGE SCHEMAS DONE.
UI rebuild work on this branch is done; pushed 2026-11-30 through 0b076a7.
HOME V2 (user, 2026-11-30: "not at their potential"; vision approved from mock
.impeccable/mocks/home-v2.html, but build it with excellent UI, not the mock's look). Steps:
 1 DONE one connection-string field: no provider tiles; shared/lib/connection-target.ts
   (provider, place this-machine/other-machine/file/memory, host/port/database/user/path,
   suggestedName, shortPath); detection line replaces the examples hint once it parses;
   project name follows the string until the user types one; SQLite create box only for files.
 2 DONE returning layout: "Welcome back", 5 recent projects left of the form (stacked on phones),
   rows carry shared/ui/place-tag.tsx + targetDetail; main waits for the projects list (no flash).
 3 DONE projects page: place tag inline under the name (not a column: the hover actions cover
   the right side), "database · user x" or short path instead of the URI, provider text column
   gone (sr-only), "Where" filter (at= in URL; files count as this machine), database type as a
   menu (MenuRadioItem in shared/ui/menu).
 4 DONE sample database: POST /api/sample -> studio.OpenSample builds internal/sample
   (bookshop.sql embedded, seed 40/table, built in .part then renamed) into Config.SampleDir
   (main: ~/.nexusql/sample) once, then reopens the same project by URI (rename-safe).
   409 when -no-files / -sqlite-dir. UI: connect/_components/sample-card.tsx (SampleCard first
   visit beside the form, SampleLink under the form once projects exist), via useConnect.
HOME V2 COMPLETE. Harness: d18-harness/sample-shots.spec.ts (SEED=0 for first visit).
Show the user real screenshots (d18-harness/pages.config.ts seeds made-up projects;
form.spec.ts, pages.spec.ts) before each commit.
Found while shooting: seed ignored numeric
CHECKs (reviews.rating BETWEEN 1 AND 5 skipped every row). FIXED: db.RangeOf + Field.Range
on all three dialects (pg quotes negatives '-100', MySQL prints -(100)), seed picks inside.
The note below is the previous session's plan, now done.

RESUME HERE (user, 2026-11-28, after pushing feat/ui-rebuild): finish the leftover issues
before group D, in this order: (a) web-design-guidelines review of the SQL dock, Export
and Seed screens (skipped when they were built); (b) remove the legacy tokens now that
every screen has moved over; (c) row-count estimates (own commit; sidebar count + bar,
Structure Rows column; pg/mysql catalog estimates behind the provider interface).
Then DISCUSS with the user a real-world approach for very large schemas (400 tables
~21s to first render; see PERF below); the user wants a proper approach, not a timeout bump.
Only then group D (14 states/a11y/keyboard/1024px, 15 polish + critique).

2026-11-29: (a) under way. Seed review done; found and fixed: closing the dialog left the
seed running, so rows could land after it was dismissed (now aborts; conformance
SeedCancelled proves rollback on all three). SQL dock + Export findings fixed: editor
label and Escape hint, errors announced, blocked clipboard reported, Export retry and
keyboard-scrollable code. (a) DONE. Left for step 14: result table not virtualised (capped
at 1000 rows), Clear has no undo, History trigger uses the browser focus ring, Export header
does not wrap at 1024px, seed result not announced.
Fixed 2026-11-29: two query columns with one name showed one value twice. /api/query rows
are now arrays in column order (db.QueryResult.Records() for by-name reads); JSON copy
numbers a repeated key. NEXT: (b) legacy tokens, then (c) row-count estimates.
(b) done 2026-11-29: old colour/radius tokens, unused server-status overlay and type-badge
map removed; before/after screenshots match (harness d18-harness/tokens.spec.ts).
(c) done 2026-11-29: GET /api/schema/row-counts, Provider.RowCounts. Counted exactly up to
10k (pg, mysql) or 100k (SQLite), then the database's estimate (~) or a floor (+). Sidebar
count + bar, Structure Rows column. Diagram card headers have no count (DESIGN.md asks).
LEFTOVERS DONE. NEXT: discuss the large-schema approach with the user, then group D.
The 400-table e2e test fails under load (also without this change), passes when quieter.

PINNED (user, 2026-11-29: do after the app is finished on this branch): large schemas.
Measured first card: 25 tables ~2.3s, 50 ~3s, 100 ~4s, 200 ~9-12s, 400 ~20-30s. Proposal,
not yet approved: (1) up to 100 tables must feel good; (2) above ~150 show the chosen
table and neighbours with "Draw all tables" (comp first); (3) move the 400-table e2e out of
the normal run; (4) update PRODUCT.md "several hundred". Estimate 1-1.5h.

1. Group C done 2026-11-28. Step 13 seed comp .impeccable/mocks/workspace-seed.html (v2) approved
   2026-11-28 ("not bad, let's see it in action"; v1 rejected as not good enough): plan list
   in insert order with per-table counts and ticks, live sample of the selected table,
   one-transaction footer, wait state with Stop (abort the request), results with problems
   explained. b171fc0 restyled scrollbars app-wide (transparent track, thin thumb).
   Backend: seed.Options.Tables (per-table counts; keys to tables left out point at up to
   1000 existing rows, read via FetchRows BEFORE the tx: SQLite's tx holds the only
   connection, reading inside deadlocks); POST /seed/sample -> seed.Generate (rows, refs,
   auto; nothing written). Conformance SeedChosenTables on all three dialects.
   GET /seed/plan gives the server's insert order (no TS copy of the cycle breaking).
   Dialog done: features/seed/_components/seed-dialog.tsx (old modal + hook removed),
   lib/plan.ts (planRows, needsLabel "existing X rows" for parents switched off, seedBody,
   totals), shared/hooks/use-seed.ts query options; Stop aborts the fetch (server rolls
   back). Step 13 complete: GROUP C COMPLETE, stop and summarize for the user. Step 12 comp
   .impeccable/mocks/workspace-export.html approved 2026-11-28 with changes: PNG file named
   after the project (quizify-diagram.png, quizify-<table>.png for a scope). Structure
   sections now stack full width (user: side-by-side boxes left gaps). Backend: GET
   /export/{format}?tables=a&tables=b renders just those (db.Schema.Subset: relations
   between kept tables only, keys to dropped tables become plain columns, unused enums
   dropped; unknown name is 400). Export view done: Include switch (URL include=table|linked,
   only with a known ?table=; export/lib/scope.ts), file name + table/line counts, Wrap
   lines, CSS-counter line numbers. Diagram image done: local "png" format leads Diagrams;
   canvas useDiagramImage lays out the (picked) schema and renders an off-screen,
   uncontrolled React Flow (controlled nodes never report measured, so
   useNodesInitialized stays false), captured via lib/capture.ts; options Group regions /
   Transparent background; names via shared/lib/image-name.ts (<project>-diagram.png,
   -<table>.png, -<table>-and-linked.png), canvas Save as PNG too. Structure "Copy as" done (header menu,
   fetches export?tables=<table>). Step 12 complete. Next: step 13 seed flow, comp first. Step 10 structure done
   (comp .impeccable/mocks/workspace-structure.html approved 2026-11-28): Structure tab
   (view=structure), StructureView in features/workspace/_components; lib/structure.ts
   (columnRules, deleteEffect, tableOverview) unit-tested; SqlCode in shared/ui shared with
   the details card; no Group/Rows columns until groups move out of the canvas and row
   counts land. Guidelines review done (links with hrefs, translate="no", live "Copied").
   Step 11 SQL dock: comp .impeccable/mocks/workspace-sql.html approved 2026-11-28 (resize +
   maximize, line numbers, run selection, typed result header, right-aligned numbers, error
   line + near-miss table suggestion, persisted per-project history). Backend first: query
   results carry columnTypes (QueryResult.ColumnTypes; pg names by OID via pgtype.Map, so
   int4/text; enums read ""), conformance-tested on all three dialects. Dock done: console/lib/console.ts
   (toRun, nearMiss only weighs words from the SQL that ran, errorLine, isNumeric,
   clampHeight, load/saveHistory per project in localStorage), sql-dock.tsx (separator
   resize: drag/keys/double-click, maximize, gutter, Run selection, typed headers).
2. PERF (found 2026-11-28, pre-existing, fails e2e "first view fits every table of a large
   schema" under load at 835d3e9 too): 400 tables take ~21s from schema to first card in the
   prod build (layout alone ~2.5s in Node). Dev CPU profile: React Flow NodeWrapper/
   NodeRenderer re-render all nodes repeatedly while measuring, MiniMap nodes ~8s,
   GroupOverlay ~3.4s. Harness: d18-harness/big.spec.ts (prod) and big-dev.spec.ts (dev).
3. Pending: row-count estimates (own commit). After group C: stop and summarize.

## Stage 3 export formats (user decision 2026-11-21, revised 2026-11-22)

Renderers on the step 17 export model, each with goldens per dialect and a real tool check:
SQL DDL, Mermaid ER, DBML, and ORMs/builders across languages: Kysely (kept at the user's
request), TypeORM, SQLAlchemy, GORM. See plan group B above.

Considered and deferred (user, 2026-11-22: "no group G for now"): Java/JPA, PHP/Laravel
(migration + Eloquent models), Rust (Diesel/SeaORM/SQLx), .NET EF Core. Each needs a new
toolchain in the export check, and the SQL DDL export already feeds their usual paths
(Flyway/Liquibase take SQL files; Laravel loads database/schema/*.sql); Rust and EF Core
tools generate from a live database themselves. Revisit only on user demand, JPA first.

## Half-done files

None.

## Planned dependency updates (after CI step)

- Go: minor/patch only (lipgloss, gofakeit, chi, mysql, pgx, modernc sqlite).
- Web: minor/patch incl. next + eslint-config-next 16.4.6 together; elkjs 0.12 alone;
  @types/node pinned to ^22 (CI Node), not 26.
- html-to-image stays exact 1.11.11: 1.11.12+ regressed image export with React Flow.
- Decided 2026-11-21: adopt @tanstack/react-table 9, @xyflow/react 13,
  react-flow-smart-edge 5 and eslint 10, but only where they fit our code. TypeScript 7
  is NOT adopted; stay on TypeScript 5.
  - Timing: each major lands with the work on the surface it touches. react-table 9 goes
    with the Stage 3 Explorer grid; xyflow 13 + smart-edge 5 go together with Stage 3
    Canvas (smart-edge peers on xyflow); eslint 10 is a tooling step once
    eslint-config-next supports it.
  - Gate: check changelogs and peer ranges first, then one major per commit with a smoke
    test of the affected surface. If a major conflicts with our code (breaking API we
    rely on, peer mismatch, regression like html-to-image 1.11.12+), don't force it:
    stay on the current major and record why here.


## Stage 4 candidates (after feat/ui-rebuild merges; not on this branch)

Not yet a planned stage: agree scope and order with the user first. Also due then: saved
credentials are plaintext in ~/.nexusql/projects.json (see Stage 2 notes).

SQLite paths (user, 2026-11-30). A file picker was considered and NOT chosen: a browser
can't give a page a file's absolute path, so it would need a server-side folder browser
(mock .impeccable/mocks/sqlite-picker.html) or a native dialog (zenity). Too much for a pick
made once per project. What's actually painful today:
 1 The URI field takes only sqlite:///absolute/path; a pasted /home/you/app.db, ~/app.db or
   C:\data\app.db fails.
 2 Windows paths likely don't work at all: sqlite extractPath requires a leading "/".
 3 File managers already copy paths: macOS ⌥⌘C; Windows Shift+right-click "Copy as path"
   (adds quotes); Linux Ctrl+L.
Plan (~1-2h, own commits, TDD):
 a Accept any pasted path in the URI field and turn it into the URI: plain paths, ~ (expanded
   on the server), C:\… and "C:\…" with the quotes Windows adds.
 b Fix Windows paths on the server (sqlite:///C:/…), with unit tests; not provable on Linux.
 c File not found: say so clearly and list the .db/.sqlite files in that folder (catches typos).
 d A one-line hint under the field on how to copy a path on your OS.
STAGE 4 started 2026-12-01 on feat/sqlite-paths (main fast-forwarded to 8a47c51 and pushed).
 a+b DONE (one commit: same Go function): sqlite filePath(rest, goos, home) reads ~, C:/ with or
   without the leading /, backslashes and \\\\shares on Windows (unit-tested per OS; not run on
   Windows); dsn via uriPath gives drives a leading /. Client asConnectionString turns pasted
   paths (quoted, ~, C:\\, \\\\share, file://) into the URI for detection and submit; field keeps
   what was pasted. A bare file name asks for the full path. Harness: d18-harness/paths-shots.spec.ts.
 c DONE: missing file -> ConnectError reason "file" + Nearby (db/sqlite/sqlite3/db3 beside it,
   closest by edit distance first, rest by name, max 8); missing folder -> reason "folder".
   API sends "nearby"; ApiError.nearby; error box lists them as buttons that open that file
   (pathBeside). Harness: d18-harness/nearby-shots.spec.ts.
 d DONE: connect/lib/copy-path-hint.ts (mac/win/linux from userAgentData.platform, else
   navigator.platform; null otherwise), third line of the empty-field help; placeholder
   "postgres://… mysql://… or a file path". Unverified: what the user's Linux file manager
   pastes after Ctrl+C (plain path and file:// are both handled). Harness hint-shots.spec.ts.
SQLITE PATHS COMPLETE; merged to main ea794eb 2026-12-01; merged branches deleted (user asked).
SAFE PROJECT STORE (user agreed 2026-12-01, branch feat/safe-project-store): keep projects.json
(small, readable; SQLite app db later when history/layouts move server-side), in this order:
 1 DONE atomic save: writeAtomic (CreateTemp in ~/.nexusql, Sync, rename); first tests in
   internal/projects (store_test.go). Sync is untested by design (power loss only).
 2 DONE two running copies: every store call rereads projects.json first (refresh; a bad read
   keeps the last good list), plain Mutex now. Same-instant saves can still race (no
   cross-process lock in the stdlib; not worth a dependency for one user's two windows).
 (side commit 2026-12-01: GitHub showed the repo as ~45% JS; it was skill scripts. hallmark deleted,
   .gitattributes marks .claude/** linguist-vendored, CLAUDE.md line updated.)
 3 DONE passwords in the OS keychain (user: all of them, no host rules). projects.NewStore(Secrets):
   keychain holds the whole URI by project ID (service "NexusQL"), file keeps it redacted with
   "secret":"keychain"; read once a run (cache); moved over on start; nil / no answer / refused
   write -> file (PasswordsIn). GET /projects sends "passwords"; LocalNotes says which.
   main -keychain (default true). EVERY test server runs -keychain=false (web/playwright.config.ts,
   d18-harness configs): never let tests reach the user's real GNOME Keyring.
   INCIDENT 2026-12-01: the user's `make dev` (air) rebuilt on the main.go edit and moved their 5
   real projects into their keyring. User: fine, they are local, will recreate if needed; leave.
   RELEASE NOTES must say: upgrading moves passwords to the keychain; an older NexusQL reads
   them as **** (downgrade = re-enter passwords). Not covered: keychain prompts on macOS for a
   rebuilt unsigned binary (untested, no Mac here).
 + DONE note: passwords get their own line (KeyRound) under "Projects are saved in …projects.json."
   (user read the old one-sentence note as "everything is in projects.json").
 + ci go-os job: go test sqlite/projects/sample + build on windows-latest and macos-latest with
   NEXUSQL_KEYCHAIN_TEST=1 (TestRealKeychain: real Credential Manager / Keychain round trip and
   the 2560-byte Windows cap; the mock test skips there). Never set that variable locally.
   First run pending: watch for Windows rename-over-open-file in TestSavesNeverLeave… .
SAFE PROJECT STORE merged to main 6459237 and pushed 2026-12-01 (user: "continue later").
PINNED FOR LATER STAGES (user, 2026-12-01):
 a Check the first ci go-os run (Windows/macOS): TestRealKeychain, Windows paths through a real
   connect, TestSavesNeverLeave… (Windows may refuse rename over an open file). Fix on a branch.
 b Release notes for the next tag: passwords move to the keychain; older versions read ****.
 c Open ideas, not agreed: `nexusql ./app.db` from the command line; NexusQL's own SQLite db
   (~/.nexusql/nexusql.db) once SQL history/layouts move server-side.
 d feat/safe-project-store is merged; delete it only when the user asks.
 e First ci run on main 6459237: go, integration, e2e pass. web fails at typecheck (every run since
   Nov 21): no next-env.d.ts in CI, so `*.png` imports are unknown; `next typegen` before tsc fixes
   it (reproduced in a worktree). export (make export-check, since 8a47c51), Windows and macOS
   (go test) fail; their logs need gh auth.
   FIX on fix/ci: web -> `pnpm exec next typegen` step before typecheck (CI only; locally next dev
   writes next-env.d.ts).
   export -> MySQL TypeORM limit now drops Field.Range with the CHECKs (TypeORM makes no CHECKs on
   MySQL; Range, added for the seeder, is read from them). Reproduced and fixed locally.
   Windows/macOS (gh now signed in; `gh run view <id> --log-failed`): golden files came out CRLF
   (.gitattributes testdata eol=lf); deleted-open-file test skips on Windows; macOS hung 10 min
   in keychain Set (locked login keychain prompts) -> CI makes an unlocked ci.keychain.
   Keychain calls time out after 10s (projects.withTimeout); past it the run keeps passwords
   in the file and they move next start.
   Windows: saving retries the rename for up to 1s on Access is denied (a reader holds
   projects.json); verified only by CI's TestSavesNeverLeaveAHalfWrittenFile on windows-latest.
   PR #1: all pass but macOS TestRealKeychain (Set timed out). Not a locked keychain or a
   dialog: a diagnostic run (throwaway branch, deleted) showed raw go-keyring calls answer in
   ~40ms; our test's HOME=tempdir sent `security` to a home with no login keychain. The test
   now restores HOME after opening the store; the ci.keychain step is gone.
TRIMMED web tests (user, 2026-12-01: "many are not needed"): 8 e2e cut where unit tests already
cover the logic (unique-key edge, focus fade, copy-path hint, console types/misspelt, column fit,
rows-per-page URL, projects db filter URL, ? shortcut list), password-note unit test, and the
150-table layout variants (30 and 400 remain).
RELEASE v0.4.0 (user, 2026-12-02): dependency updates on chore/dependency-updates, then release
notes and tag. Last release v0.3.1 (2026-09-14).
 1 DONE Go: gofakeit 7.18.11, go-sql-driver/mysql 1.11.0, modernc sqlite 1.64.0 (unit +
   integration on all three databases pass).
 2 DONE web (minor/patch): react-query 5.108.4, xyflow 13.0.3, elkjs 0.12.2, lucide 1.84,
   playwright 1.65.1, vitest 5.1.2, user-event 14.6.13, types; pnpm 12.25.1. Held back:
   html-to-image 1.11.11 (exact), @types/node ^22, jest-dom 8 and eslint 10 (majors).
 3 DONE notes: docs/releases/v0.4.0.md (written for people; keychain move + downgrade first).
   release.yaml passes docs/releases/<tag>.md as goreleaser --release-header when it exists;
   goreleaser's commit changelog stays below it.
RELEASED v0.4.0 2026-12-02 (tag on 5a8e9c2; CI green on main except macOS, never acquired by a
runner; passed on PR #1). Linux archive checksum-verified and smoke-run. chore/dependency-updates
merged; delete it only when asked.
UPDATE + UNINSTALL (user, 2026-12-02; branch feat/update-uninstall; ships as v0.4.1):
 1 DONE `nexusql update`: internal/selfupdate (latest tag from the GitHub API, archive +
   checksums.txt, verify, extract, move the running binary to .old, swap in, roll back on
   failure; .old removed at once except on Windows, where the next start clears it).
   ErrNeedsAdmin -> "sudo nexusql update" hint. Builds from source refuse. An unknown word
   now exits 2 instead of starting the server (0.4.0 runs the server for `nexusql update`).
   Checked against the real release: a 0.3.1 build updated itself to 0.4.0.
   INCIDENT: my second check ran the released 0.4.0 (no update command) without HOME
   isolation; it served :7080 on the user's real data for <3 min, read only. Every manual
   binary run now gets HOME=<scratch> and -keychain=false.
   + test: an update into a folder it cannot write reports ErrNeedsAdmin, binary unchanged.
 2 DONE `nexusql uninstall` (cmd/nexusql/uninstall.go): asks before deleting data (default
   keep); projects.RemoveAll deletes each project's keychain entry, then ~/.nexusql; a
   refusing keychain stops it and keeps folder + binary (IDs needed to find the entries).
   Refuses under sudo (HOME and keychain would be root's). Binary: os.Remove; Windows renames
   to .old and a detached cmd deletes it after exit (untested, no Windows here). No write
   access -> prints "sudo rm <path>" (Windows: del from an admin terminal). -h lists both.
 3 DONE README: Windows zip, Updating, manual install with versioned archive names (the old
   latest/download links 404'd), checksum example, Uninstalling via the command; install.sh tip.
 4 DONE docs/releases/v0.4.1.md.
RELEASED v0.4.1 2026-12-02 (tag on 04f36db; first fully green CI on main, macOS included).
Released linux_amd64 verified in a scratch HOME: checksum OK, update says latest, unknown word
exits 2, uninstall (keep data) removes the binary. Merged branches left: chore/dependency-updates,
feat/update-uninstall (delete only when asked).
User installed 0.4.1 with install.sh: fine, but "run \033[…mnexusql\033[0m to start" printed raw
codes (old bug: info/success used %s). Fixed with %b on fix/install-colors; install.sh is fetched
from main, so it reaches users on push, no release needed.
README: release badge (shields.io, reads the latest GitHub release, never goes stale) and CI badge
at the top (user asked for the version number in the README, 2026-12-02).
OPEN A FILE (user chose it 2026-12-02, branch feat/open-file): `nexusql ./app.db [flags]`.
 studio.OpenFile: abs path -> sample.URI; reuses the file's project, else saves one named after
 the file ("app", "app 2" when taken); missing file is an error, never created. server.OpenFile
 wraps it; main: isFileArg (separator, .db/.sqlite/.sqlite3/.db3, or an existing file; else
 "unknown command"), flags after the file reparsed, one file only, openError words a missing
 file + "beside it:" names. Link /?open=<id> (studioLink keeps ?token first); openBrowser waits
 for the port, then xdg-open/open/rundll32; -browser=false turns it off (tests use it).
 Web: useOpenFromLink(id, projects, connect.mutate) in ConnectView (errors use ConnectFailure);
 app/page.tsx wraps the view in Suspense. e2e "a link naming a saved project opens it".
 Verified with the built binary + headless Chromium. Not tested: auto-open on a real desktop.
 Notes docs/releases/v0.4.2.md.
RELEASED v0.4.2 2026-12-02 (tag on d473307; CI all green). Checked: a released 0.4.1 ran
`nexusql update` -> 0.4.2, then opened ./notes.db as project "notes" (scratch HOME, -browser=false).
feat/open-file merged; delete only when asked.
INDEX SHAPES (user chose it 2026-12-02, branch feat/index-shapes; unsupported shapes in an export
 become a comment holding the SQL, user's call). Step 1 introspection: db.Index gains Parts
 ([]IndexPart{Column|Expr, Desc}), Unique, Where; Columns keeps column parts only. Table.Unique
 holds only full, column-only unique sets; other unique indexes are Indexes with Unique=true.
 PG pg_get_indexdef per key + indoption + pg_get_expr(indpred); MySQL STATISTICS.EXPRESSION +
 COLLATION; SQLite index_xinfo + texts split from sqlite_master.sql (indexText). Conformance
 "indexes keep their sort order, expressions and WHERE" (Keys.NoPartialIndexes for MySQL);
 expressions are bare (no outer parens). Exports skip non-plain shapes for now (model.go TODO).
 Step 2 web: schema.ts Index gains parts/unique/where; tableKeys spells an index as SQL
 ("(created_at DESC, id)", "(lower(email))", "(email) WHERE …"; isCall leaves one function call
 unwrapped), kind UNIQUE for unique ones; columnRules marks "indexed" by parts[0].column.
 Checked on a built binary (Structure view, scratch accounts.db).
 Step 3a exports: export.Index gains Parts/Unique/Where (+ Plain; Unique implies WHERE or an
 expression, so Plain ignores it). SQL DDL writes every shape (expression keys in parens);
 IndexSQL + indexNote: every other format writes a non-plain index as "<format> cannot declare
 this index; add it in a migration:" + the SQL, above the table. Export fixtures (all 3 dialects)
 gained posts_recent (DESC), posts_title_lower (unique lower(title)), posts_live_title (partial,
 not MySQL). dbtest typeormIndexes/sqlalchemyIndexes/gormIndexes = what each ORM declares;
 declared() drops the rest from the round trip's want (deepTables now clones Indexes).
 make export-check green.
 Step 3b SQLAlchemy: declares every shape: Index(name, 'col' | text('<key as CREATE INDEX lists
 it>'), unique=True, <SQLDialect.SQLAlchemy>_where=text(...)); sqlWriter.keys shared with SQL.
 create_all round trip recreates all three on every dialect.
 Step 3c GORM: index tags per part (sort:desc), expression parts on the table's first field as
 expression:(expr), unique + where on every part (GORM keeps the first); gormComma escapes
 commas as \, (GORM splits settings on them). AutoMigrate round trip recreates all three.
 Step 3d TypeORM: @Index(name, [props], { unique, where }) when every part is an ascending
 column (typeormDeclares); DESC and expressions stay a comment (TypeORM has neither).
 Step 3e Prisma: @@index([field(sort: Desc), …]) for column-only, full indexes (prismaDeclares);
 expression and partial ones stay a comment (no stable Prisma form). prisma validate green.
 Step 3f DBML: expression keys in backticks, [unique, name: …] (dbmlDeclares); DESC, WHERE and
 expressions holding a backtick (all of MySQL's) stay a comment. @dbml/core parses all three.
 OPEN: Drizzle can state every shape (.desc(), sql``, .where(), uniqueIndex) but the checker
 only type-checks it; verifying needs drizzle-kit (new dev dependency), user's call. Until
 then Drizzle keeps non-plain indexes as a comment.
 Notes docs/releases/v0.4.3.md. RELEASED v0.4.3 2026-12-02 (tag on 9710ea0, CI all green);
 checked: released 0.4.2 `nexusql update` -> 0.4.3, then read a partial index (scratch HOME).
 feat/index-shapes merged; delete only when asked.
SEED VS CHECKS (user chose it 2026-12-02, branch feat/seed-checks). Probe (50 rows, SQLite):
 retries already cope with >0, BETWEEN, <> '', IS NOT NULL OR, = lower(); failing: length(code) = 3
 (every row), date bound born < '2010-01-01' (24%), column order lo <= hi / ends_at > starts_at
 (rare, grows with rows). Step 1 refactor: Table.ApplyChecks(syntax, clean) sets Allowed/Range
 from Table.Checks for every dialect (PG clean = casts + ANY(ARRAY) -> IN; MySQL clean =
 charset introducers; SQLite none); fieldNamed matches exactly, else ignoring case.
 Step 2 lengths: RangeOf reads = (col = n is n..n); LengthOf reads length/char_length/
 character_length(col) with RangeOf's shapes, refusing a bare column beside them; Field.Length;
 seed fitLength cuts or pads text into it (not Allowed/enum values). PG unwrap keeps a call's
 own parentheses (isKeyword lists words that are not calls). Conformance "text lengths".
 Step 3 dates: literal() reads a quoted 'YYYY-MM-DD[ HH:MM:SS]' as Unix seconds (UTC), so Range
 bounds date/timestamp columns; seed whenWithin moves when()'s window inside it via within()
 (step a day for DATE), in UTC. Timestamptz values now end +00:00: MySQL rejected +00 (bug was
 hidden because fixture TIMESTAMP columns were nullable or defaulted). Conformance "date bounds".
 Step 4 order: OrderOf reads col op col; Table.Ordered []Order{Low, High, Strict} (both must be
 fields: CURRENT_DATE is not); seed order() swaps a reversed pair (numbers as numbers, else text;
 foreign keys untouched). Probe after: all ten shapes seed 500/500 rows. Equal values under a
 strict order still rely on the retries.
feat/seed-checks merged to main + pushed 2026-12-02 (195d5ce); NO TAG: user wants releases
 batched into major changes.
DDL FIDELITY (user chose it 2026-12-02, branch feat/ddl-fidelity). Plan: 1 generated columns,
 2 views (comp first: sidebar), 3 column comments, 4 MySQL ON UPDATE CURRENT_TIMESTAMP.
 Step 1a: Field.Generated{Expr, Stored}: PG information_schema generation_expression +
 attgenerated; MySQL EXTRA STORED/VIRTUAL GENERATED + GENERATION_EXPRESSION (unescapeClause);
 SQLite PRAGMA table_xinfo (hidden 2/3; 1 = virtual table column, skipped) + generatedExprs from
 CREATE TABLE. Seeder skips them: before, seeding any PG/MySQL table with one failed every row,
 and SQLite did not list them at all. Harness.NoVirtualGenerated (PG < 18).
 1b: studio UpdateRow refuses a generated column (ErrInvalid, names the expression); grid
 editable() = not PK and not generated, header sub says "generated"; Structure rule "computed as
 <expr>" (+ "· virtual"). Shots shown to the user.
 1c-sql: SQL DDL writes GENERATED ALWAYS AS (expr) STORED|VIRTUAL (same on all 3 dialects);
 fixtures' "order items" gained "line total" (stored) and label (virtual, not on PG). The ORM
 round-trips wrap want in uncomputed() until each ORM declares them; remove it per ORM.
 1c-sqlalchemy: Computed(expr, persisted=stored), expr through escapeBinds (SQLite fixture
 label is ':x' || qty for that).
 1c-gorm: type tag "<type> GENERATED ALWAYS AS (...) STORED|VIRTUAL" plus "->" (checked by hand:
 without it GORM's Create fails "cannot INSERT into generated column"); generatedClause shared
 with the SQL DDL.
 1c-typeorm: generatedType + asExpression (works on all 3 with typeorm 1.1.2); TypeORM then
 creates typeorm_metadata, now a tool table (IsUserTable), and dbtest comparable drops tool
 tables. uncomputed() removed: every ORM round-trip checks generated columns.
 1c-drizzle: .generatedAlwaysAs(sql`...`), with { mode } where DrizzleDialect.GeneratedMode
 (MySQL, SQLite; Postgres takes none: tsc fails with one, checked). sqlTemplate shared with defaults.
 1c-kysely: GeneratedAlways<T> (as identity ALWAYS).
 1c-notes: Prisma gets a comment above the model with each generated column's SQL
 (generatedNote); DBML a column note: 'GENERATED ALWAYS AS (...) STORED'. Mermaid unchanged.
 Multi-line SQL: gormEscape escapes \n \r (a raw newline made reflect drop the whole tag, so
 AutoMigrate made a plain column: also hit multi-line CHECKs/defaults); oneLine for the Prisma
 and DBML notes. SQLite fixture label expression spans two lines.
 STEP 1 (generated columns) COMPLETE.
 Step 2a views read: Schema.Views []View{Name, Schema, Fields, Definition} (a list apart from
 Tables, so seed/export/relations need no filter). PG: relkind 'v' + pg_get_viewdef in the
 column query; MySQL splitViews (VIEW_DEFINITION with `db`. prefixes stripped); SQLite
 sqlite_master type='view' + viewSelect + table_xinfo. Before: PG/MySQL listed views as tables
 (seed would insert through a simple PG view; SQL export wrote CREATE TABLE); SQLite hid them.
 Materialized views (PG relkind 'm') not read. UNTIL 2c: PG/MySQL views no longer show in the UI.
 2b-sql: export Model.Views in viewOrder (by name, then after views their SELECT names, word
 match; cycle keeps name order); SQL writes CREATE VIEW after the FKs. Fixtures: b_open_posts,
 a_open_titles (reads b_). MySQL view enum columns become text + Allowed (no stray enum type).
 ORM round-trips wrap want in viewless() until each declares views; remove it per ORM.
 2b-typeorm: @ViewEntity({ name, expression, dependsOn: View.Reads }) + @ViewColumn; synchronize
 recreates the views exactly on all 3. Fixture views alias title AS "post title".
 2b-drizzle: <dialect>View(name, { columns }).as(sql`...`) (DrizzleDialect.View); tsc passes.
 2b-kysely: a row interface per view (no Generated wrappers), listed in DB after the tables.
 2b-sqlalchemy: event.listen(Base.metadata, 'after_create'/'before_drop', DDL(...)) so
 create_all makes the views and drop_all drops them first (% doubled for DDL; fixture view has
 LIKE '%draft%'). sqlacheck now runs create_all, drop_all, create_all.
 2b-gorm: CreateViews(db) runs the CREATE VIEWs in order, after AutoMigrate; gormcheck.Main
 takes it (nil without views). viewless() removed: every ORM round-trip checks views.
 2b-notes: Prisma and DBML end with a // comment holding each CREATE VIEW (viewNote).
 Mermaid unchanged. 2b COMPLETE.
 2c comp .impeccable/mocks/workspace-views.html APPROVED 2026-12-02 ("Build it as shown"): sidebar
 Views group (eye icon, no row bar), Structure for a view (view tag, name+type columns, Reads
 from links, CREATE VIEW box, no Copy as), Data read-only notice, Diagram tables only, Ctrl+K
 finds views. 2c-server: studio readable() serves rows/count/DDL of a view; table() (edits,
 seed sample) says "<name> is a view; views are read-only".
 2c-web: /api/schema returns views (it had its own response struct, dropping them); web View
 type, viewReads() (same word rule as Go); sidebar Views group + "<view> reads" group; Structure
 ViewStructure (DdlBox shared with tables); Data notice for views; Ctrl+K lists views as table
 items with detail "view · N columns". e2e structure.spec "a view is listed apart...".
 Guidelines review: translate="no" on sidebar names (tables too), notice says what to do.
 STEP 2 (views) COMPLETE. NEXT: step 3 column comments (PG, MySQL), step 4 MySQL ON UPDATE.
 Step 3 (comments): 3a read: db.Field.Comment (PG col_description, MySQL COLUMN_COMMENT);
 dbtest "Comments" group from Harness.Comments (empty on SQLite: no comments).
 3b SQL DDL: SQLDialect.InlineComments (MySQL COMMENT '...', else COMMENT ON COLUMN after the
 table) + BackslashEscapes (MySQL doubles \ in literals; sqlWriter.str). Export fixture comment on
 users.email has ' + newline + backslash. ORM round trips use uncommented() until each format
 declares comments; drop it per format. NEXT 3c: TypeORM, SQLAlchemy, GORM, Prisma ///, DBML note,
 Drizzle/Kysely (JSDoc), then Structure shows the comment.
 3c TypeORM comment: option (done). SQLAlchemy comment= (done). GORM comment: tag (done; on
 MySQL backslashes doubled: GORM's driver writes it via Explain, which doubles only quotes).
 Prisma: /// lines above the field (one-cell rows in align). uncommented() removed: every
 round-tripping format keeps comments. internal/export/comment_test.go covers doc-comment formats.
 fix: dbmlString: @dbml/core 11.1.0 reads \ in '...' as itself (only \' escapes) but in '''...'''
 as an escape; text with \ or a newline now goes in ''' (string defaults with \ were doubled).
 DBML: comment in the column note, then the generated clause (one note per column).
 Drizzle + Kysely: JSDoc above the column (jsDoc in kysely.go, */ escaped; Drizzle has no
 comment API). Mermaid left as is. NEXT 3d: Structure shows the comment under the column name.
 NOTE gofmt turns '' in a doc comment into a curly quote: write "triple quotes", not the quotes.
 3d Structure: Comment under the column name (tables and views), wraps at max-w-72, keeps line
 breaks; screenshot from a scratch postgres:17-alpine container. STEP 3 (comments) COMPLETE.
 NEXT: step 4 MySQL ON UPDATE CURRENT_TIMESTAMP and charset/collation.
 Step 4: 4a read: db.Field.OnUpdate (MySQL EXTRA "on update X"); dbtest "OnUpdate" group from
 Harness.OnUpdate (MySQL only). NEXT 4b SQL DDL ON UPDATE, then the formats, then Structure.
 4b SQL DDL: ON UPDATE after DEFAULT; MySQL fixture users.joined has it. ORM round trips use
 unstamped() until each format declares it.
 4c TypeORM onUpdate: (done). SQLAlchemy: server_default=text('<default> ON UPDATE x') +
 server_onupdate=FetchedValue() (MySQL's documented way; no DDL of its own) (done).
 GORM: ON UPDATE in the type: tag (done); unstamped() removed.
 Drizzle: .onUpdateNow() on a timestamp builder (0.45.4 has it on timestamp only), else a
 trailing // comment (done).
 Prisma: @updatedAt on DateTime with ON UPDATE CURRENT_TIMESTAMP (Prisma Client sets it; Prisma
 migrations write no ON UPDATE: the user's trade-off to know) (done).
 DBML: note = comment, generated clause, ON UPDATE x, one per line (done). Kysely: nothing (the
 column stays writable). NEXT 4d: Structure rule "set to X on every update".
 4d Structure: onUpdate rule "set to X on every update" (dashed tag, like computed); screenshot
 from a scratch mysql:8.4 container. ON UPDATE COMPLETE. NEXT 4e: charset/collation (decide scope:
 MySQL column CHARACTER SET/COLLATE and PG column COLLATE when they differ from the default).
 4e read: db.Field.Collation, only when not the default: MySQL vs TABLE_COLLATION (collation names
 the charset), PG information_schema collation_name (null for default). SQLite out: COLLATE is
 only in the table SQL. dbtest "Collation" group. NEXT 4f SQL DDL COLLATE, then formats.
 4f SQL DDL: COLLATE <quoted> after the type; fixtures categories.slug (PG "C", MySQL
 utf8mb4_bin). ORM round trips use uncollated() until each format declares it.
 4g TypeORM collation: (done). SQLAlchemy: collation= inside the type call (done).
 GORM: COLLATE in the type: tag (done); uncollated() removed.
 sqlWriter.collation: bare when ^[a-z_][a-z0-9_]*$ (MySQL's form), else quoted (PG "C").
 Prisma/Drizzle: trailing // COLLATE x in the database; DBML: note line (export.collation(m, name)
 gives the SQL form). Kysely: nothing. Structure: COLLATE x under the type (tables and views).
 STEP 4 COMPLETE: Fuller SQL DDL (generated, views, comments, ON UPDATE, collations) DONE on
 feat/ddl-fidelity, not merged or pushed. Left out: SQLite COLLATE (in table SQL only), PG
 materialized views, PG 18 virtual generated (untested), MySQL table-level charset. NEXT: offer
 merge + push (no tag: batch releases).

## Stage 2 backlog (found during Stage 1, not yet fixed)

- SQL DDL leaves out what is not introspected: MySQL charset/collation and ON UPDATE
  CURRENT_TIMESTAMP, generated columns, comments, views, triggers, non-serial sequences;
  composite primary keys follow column order, not key order; tables are unqualified.
- Partial and expression indexes are not introspected, so exports (and the B6 DDL) leave
  them out; index sort order (DESC) and collations are not kept either.
- Console statements other than CALL/FETCH/EXECUTE that return rows but are not
  recognised run as writes and show a count; a MySQL CALL shows only its first result
  set (ADR 0010).
- Keys into other schemas/databases are left out of relations (close-out 2); showing
  tables from several schemas would need schema-qualified table ids end to end.
- CHECK constraints other than single-column string lists (ranges, multi-column,
  `IN (...) OR x IS NULL`) only reach `Table.Checks`, not `Field.Allowed`: the seeder
  retries then skips rows they reject.
  DONE 2026-12-02 (feat/seed-checks: ranges, lengths, date bounds, column order).
feat/ddl-fidelity fast-forwarded into main and pushed 2026-12-02 (c83df33; no tag). Branch kept.
PK ORDER (branch fix/pk-order, backlog "composite primary keys follow column order"): a key
 PRIMARY KEY (b, a) was exported and shown as (a, b), a different index.
 1 db.Table.PrimaryKey []string in key order: PG/MySQL index passes now keep the primary index
   (indisprimary / INDEX_NAME 'PRIMARY'); SQLite table_xinfo pk position. Conformance "a primary
   key keeps its key order". NEXT: 2 export model PK from it, 3 web table-keys from it.
 2 export Table.PK built from db.Table.PrimaryKey (no fallback to IsPrimaryKey flags: hand-built
   test schemas now set PrimaryKey). SQL, Prisma @@id, DBML [pk], Drizzle primaryKey() follow it
   (pk_test.go). SQLAlchemy, GORM, TypeORM flag each column, so their key is column order.
   NEXT 2b: export fixture with PRIMARY KEY (b, a), round trips; SQLAlchemy
   PrimaryKeyConstraint; GORM/TypeORM can they? else a comment.
 2b fixtures (all 3): standings(season, team, points, PRIMARY KEY (team, season)). SQLAlchemy
   adds PrimaryKeyConstraint(...) to __table_args__ when Table.keyOutOfOrder(). GORM and TypeORM
   cannot (both key in field order, no option): keyNote comment above the model; dbtest
   columnOrderKeys() puts their round trip's want in column order. SQLite PrimaryKey is nil
   without a key (was [], DeepEqual caught it). make export-check green.
   NEXT 3: web table-keys.ts uses table.primaryKey.
 3 web: Table.primaryKey; tableKeys (Structure keys list) writes PRIMARY KEY from it, in key
   order. Row editing keys stay flag-based (order does not matter there).
 PK ORDER COMPLETE on fix/pk-order (unmerged, unpushed). NEXT: offer merge + push; then the user
 picks the next major change.
fix/pk-order fast-forwarded into main and pushed 2026-12-03 (84931e3; no tag). Branch kept.
(Corrected 2026-12-03: I recommended the canvas rework as next; it was already done in group C
step 8 + large-schema work. Next real items: console rows bug, Drizzle via drizzle-kit, PG matviews.)
CONSOLE ROWS (branch fix/console-rows, backlog "unrecognised row statements run as writes"):
 MySQL CHECK/CHECKSUM/ANALYZE/OPTIMIZE/REPAIR TABLE and HELP returned rows the console dropped
 (run via Exec as writes; CHECK TABLE even asked for confirmation). sqlscan classifies them:
 ... TABLE forms have Rows; CHECK/CHECKSUM/HELP do not write. PG ANALYZE (no TABLE) unchanged.
 Conformance "statements that report rows show them" from Harness.RowStatements (MySQL four,
 PG a parenthesised UNION). Still open from that backlog line: a MySQL CALL shows only its
 first result set (ADR 0010).
fix/console-rows fast-forwarded into main and pushed 2026-12-03 (2361799; no tag). Branch kept.
MATERIALIZED VIEWS (user OK'd 2026-12-03, branch feat/materialized-views; Postgres only).
 Before: invisible (information_schema.columns leaves them out). Plan: 1 read, 2 exports, 3 UI.
 1 read: db.View gains Materialized + Indexes. postgres/matviews.go reads relkind 'm' columns from
   pg_attribute (+ pg_get_viewdef, comments); introspectIndexes(tables, views) gives a view its
   indexes by name, unique ones as Index{Unique} (views have no Unique sets). Schema.Views sorted
   by name. Conformance "MaterializedViews" from Harness.Materialized (top_books + unique index).
   Until step 2 the SQL export writes them as CREATE VIEW. Unpopulated (WITH NO DATA) ones fail
   to read rows: check in step 3.
 2 exports: export.View gains Materialized + Indexes (built with the table index helpers via
   View.table()). ViewStatements = CREATE [MATERIALIZED] VIEW + CREATE INDEXes (ViewSQL joins
   them; GORM CreateViews and SQLAlchemy after_create run them one by one); DropViewSQL drops
   the right kind (drop_all failed on DROP VIEW of a matview: mutant). TypeORM materialized: true
   + @Index on the ViewEntity (TypeORM 1.1.2 creates view indexes); Drizzle pgMaterializedView
   (DrizzleDialect.MaterializedView), indexes as a SQL comment; Prisma/DBML notes via ViewSQL.
   PG export fixture: c_open_counts (count by status over b_open_posts) + unique index.
   make export-check green; 5 mutants each fail a round trip. NEXT 3: UI (Structure tag
   "materialized", its indexes; Data reads rows; unpopulated WITH NO DATA case).
 3a db: View.Unpopulated (relispopulated false, i.e. WITH NO DATA): reading one fails until a
   REFRESH. Conformance: empty_books in Harness.Materialized.
 3b web: View.materialized/indexes/unpopulated. Structure: "materialized view" tag, rows "stored
   from the query below and change on REFRESH MATERIALIZED VIEW", Indexes section (KeyList, shared
   with tables' keys list), CREATE MATERIALIZED VIEW box. Data: readOnlyReason() (lib, unit
   tested) words the notice; an unpopulated one skips the rows/count queries (total 0) and shows
   NotRefreshed ("No rows yet" + the REFRESH statement). Checked on a scratch postgres:17 with the
   built binary: REFRESH in the console turns the empty state into rows (schema refetch on write).
   Shots: scratchpad/matviews/*.png. MATERIALIZED VIEWS COMPLETE on feat/materialized-views
   (unmerged, unpushed). NEXT: show shots, offer merge + push.
feat/materialized-views fast-forwarded into main and pushed 2026-12-03 (3b3f7db). Branch kept.
RELEASE v0.5.0 (user OK'd tagging 2026-12-03; batch since v0.4.3: seed checks, DDL fidelity,
 PK order, console rows, materialized views). Notes docs/releases/v0.5.0.md written, awaiting the
 user's OK; then tag v0.5.0 on main, push main + tag, check CI/release, then verify a released
 0.4.3 `nexusql update` -> 0.5.0 in a scratch HOME (-keychain=false).
RELEASED v0.5.0 2026-12-03 (tag on 4b2e3af; release + CI green). Checked in a scratch HOME: released
 0.4.3 `nexusql update` -> 0.5.0, update then says latest, server answers /api/health 0.5.0.
 Merged branches kept (delete only when asked). Open: Drizzle index shapes need drizzle-kit
 (user's call); MySQL CALL shows only its first result set (ADR 0010).
PG 18 VIRTUAL (branch fix/pg18-virtual): a one-off run of the PG suite on postgres:18 passed, but a
 virtual column in the export fixture broke TypeORM synchronize (refuses VIRTUAL on Postgres) and
 SQLAlchemy create_all (refuses persisted=False; its PG compiler always writes STORED), and Drizzle's
 pg builder has no mode (makes it STORED silently). Fix: test container postgres:18-alpine (CI too;
 17-only coverage dropped), NoVirtualGenerated removed, PG fixture "order items".doubled VIRTUAL;
 SQLDialect.VirtualOnlyByDefault (PG): TypeORM generatedType STORED + // note, SQLAlchemy
 persisted=True + # note, Drizzle trailing note (storedOnlyNote); dbtest storedVirtuals() for the
 TypeORM/SQLAlchemy want. SQL/GORM recreate VIRTUAL exactly. make export-check green.
fix/pg18-virtual fast-forwarded into main and pushed 2026-12-04 (902ba2b; no tag). Branch kept.
DECIDED (user, 2026-12-04): no drizzle-kit in the project, ever. Drizzle stays tsc-checked only;
 non-plain indexes stay a SQL comment. Item CLOSED; do not propose it again.
Merged local branches deleted 2026-12-04 (user asked): feat/ddl-fidelity, feat/index-shapes, feat/materialized-views, feat/open-file, feat/seed-checks, fix/console-rows, fix/pg18-virtual, fix/pk-order. Only main remains.
SQLITE COLLATE (branch feat/sqlite-collate): SQLite keeps a column's COLLATE only in its CREATE
 TABLE text, so COLLATE NOCASE was lost (exports compared case-sensitively). sqlite/checks.go:
 columnDefs() splits the body at top-level commas (generatedExprs now uses it); collations() takes
 a column's own depth-0 COLLATE, BINARY (the default) left out. Conformance Collation on SQLite
 (NOCASE; BINARY plain column with a CHECK holding COLLATE NOCASE, which the depth rule must skip).
 SQLite export fixture categories.slug COLLATE NOCASE; every ORM round trip keeps it.
 SQLDialect.FoldsNames (PG): collation names go bare unless the dialect folds them and they are
 not lower case, so SQLite writes COLLATE NOCASE, Postgres still COLLATE "C". export-check green.
RELEASE v0.5.1 (user, 2026-12-04: patch tag; working up to v1.0.0): PG 18 virtual + SQLite collate. Notes docs/releases/v0.5.1.md.
RELEASED v0.5.1 2026-12-04 (tag on 593137f; release + CI green, first CI run on postgres:18). Released 0.5.0 updated itself to 0.5.1 in a scratch HOME. feat/sqlite-collate merged, kept.
V1 CHECKLIST docs/v1-checklist.md (user asked 2026-12-04): stable CLI + projects.json format version, Windows/macOS on real machines, supported DB versions stated (run suite on PG 14-17, MySQL 8.0, MariaDB), schema gaps (triggers, sequences, cross-schema keys, MySQL table charset), -expose security review, README. Pick next work from it. On branch docs/v1-checklist, not merged.
v1 checklist merged + pushed 2026-12-04 (69012c2).
PROJECTS FORMAT VERSION (branch feat/projects-format-version; v1 checklist item): projects.json is
 {"version": 1, "projects": [...]}. load reads 0.x bare lists; version > 1 sets store.newer and
 fails (ErrNewerFormat: "saved by a newer NexusQL; update this one"), and persist refuses while
 newer is set, so neither startup nor a file replaced mid-run is overwritten. Tests: format,
 0.x file opens + resaves, newer file at start and mid-run left alone (mutants killed).
 DOWNGRADE: released 0.5.1 cannot start on the new file ("cannot unmarshal object into
 []*projects.Project"); it writes nothing. Must go in the next release notes (Before you upgrade).
projects format version merged + pushed 2026-12-04 (d628bda; no tag; next release = 0.6.0 with a Before you upgrade note).
DB VERSIONS (branch test/db-versions): dbtest/containers.go takes the image from
 NEXUSQL_TEST_POSTGRES / NEXUSQL_TEST_MYSQL (defaults postgres:18-alpine, mysql:8.4); a mariadb image
 waits for "ready for connections" x2 (the module's wait line is MySQL-only). Results 2026-12-04:
 PG 14-17 pass except fixtures using VIRTUAL (PG18-only; with STORED swapped in, Export incl. ORM
 round trips passes on 14 and 17). MySQL 8.0 passes all. MariaDB 10.11/11.4: NexusQL cannot open
 ANY database: columns query scans GENERATION_EXPRESSION NULL (fix: COALESCE, tried, reverted),
 then indexes query selects STATISTICS.EXPRESSION (absent); fixtures also use JSON (MariaDB
 LONGTEXT alias, values come back as strings) and expression indexes (unsupported). USER DECISION
 PENDING: support MariaDB or state it unsupported.
MARIADB (user, 2026-12-04: "support mariadb"; branch feat/mariadb on top of test/db-versions).
 Run: NEXUSQL_TEST_MYSQL=mariadb:11.4 go test -tags integration ./internal/db/mysql/ (also 10.11).
 Step 1 DONE, reading the schema: provider.maria from SELECT VERSION(); columns COALESCE
 GENERATION_EXPRESSION; indexes query retries without STATISTICS.EXPRESSION on error 1054
 (MariaDB, MySQL < 8.0.13); MariaDB COLUMN_DEFAULT is SQL already (mariaDefault: 'NULL' = none,
 quoted/number as is, current_timestamp() -> CURRENT_TIMESTAMP, else (expr)); ON UPDATE
 normalised; nativeType drops int display widths (keeps tinyint(1), zerofill). dbtest Keys gains
 NoExprIndexes + DefaultAction (MariaDB reports a key with no action as RESTRICT; same in InnoDB);
 dbtest.MariaDB() from the image. Keys/Columns/OnUpdate pass on MariaDB; mutants killed.
 NEXT: step 2 JSON (LONGTEXT + CHECK json_valid -> json) and Checks (length clauses read nil;
 seeded datetime '...+00:00' rejected); step 3 Export (no expression index fixture; goldens);
 step 4 CI job on mariadb.
 Step 2 DONE (MariaDB JSON + checks): MariaDB checks read with their own TABLE_NAME
 (queryChecksMaria; names are per table there, a column's check is named after the column, so
 the old join by name crossed tables: new conformance test "each table keeps its own checks").
 LONGTEXT + CHECK (json_valid(`c`)) -> JSON column, check dropped (jsonColumn). octet_length is a
 length bound. clean() strips TIMESTAMP/DATE/DATETIME/TIME before a string (MariaDB 11.4 writes
 TIMESTAMP/*WITH LOCAL TIME ZONE*/'...'). editArg also parses "2006-01-02 15:04:05Z07:00"
 (seeded timestamptz; MariaDB rejects offsets). FetchRows decodes JSON fields (jsonFields); the
 SQL console has no schema, so on MariaDB JSON shows as text there (Values.Console override).
 Collation fixture uses utf8mb4_unicode_ci on MariaDB. All but Export pass on 10.11 + 11.4.
 Step 3 DONE (MariaDB exports): Export.Dir puts MariaDB goldens in mysql/testdata/mariadb (its
 fixture swaps the expression index for DO 0). A MariaDB JSON column drops its utf8mb4_bin
 collation (implied by JSON; SQLAlchemy refused JSON(collation=...)). TypeORM round trip uses
 TypeORM's mariadb driver on MariaDB (typeorm-sync.mjs takes "mariadb"; its mysql driver writes
 AS (...) STORED NULL, which MariaDB rejects). GORMLimits skip on MariaDB. Full suite incl.
 -exportcheck passes on 10.11 + 11.4; make export-check green. check.mjs does not statically
 validate testdata/mariadb (round trips cover it). dbtest image()/MariaDB() moved to untagged
 images.go (export.go needs MariaDB() without the integration tag). NEXT: step 4 CI job.
 Step 4 DONE: make export-tools (shared setup), make mariadb-check (MARIADB=mariadb:11.4 default;
 NEXUSQL_TEST_MYSQL + -exportcheck on ./internal/db/mysql/); CI job "mariadb" matrix 10.11 + 11.4.
 Passes locally on both. MARIADB SUPPORT COMPLETE on feat/mariadb (not merged/pushed; CI job
 unproven until pushed). Release notes for 0.6.0 must cover MariaDB + the projects.json format.
RELEASE v0.6.0 notes docs/releases/v0.6.0.md (MariaDB, projects.json format + Before you upgrade); CI green on 049b129 incl. both mariadb jobs.
RELEASED v0.6.0 2026-12-04 (tag on 3466530; release + CI green). Released 0.5.1 updated itself to 0.6.0 in a scratch HOME and listed its old-format (bare list) projects.json. Branches feat/projects-format-version, test/db-versions, feat/mariadb, docs/v1-checklist, docs/v0.6.0 merged, kept.
README Supported databases + known limits (2026-12-04): bold = CI every change (PG18, MySQL 8.4, MariaDB 10.11/11.4, SQLite); PG14-17 + MySQL 8.0 checked once for 0.6.0. v1 checklist ticked. NEXT candidate: triggers (not read; every export drops them).
TRIGGERS (user OK'd plan 2026-12-04; branch feat/triggers). Plan: 1 read, 2 Structure section
 (screenshots first), 3 SQL export recreates them (round trip), 4 other formats keep a comment.
 Step 1 DONE: db.Table.Triggers []db.Trigger{Name, Timing, Events, SQL, Function}. PG
 postgres/triggers.go: pg_trigger (not tgisinternal, tgparentid = 0, tables + partitioned),
 tgtype bits -> timing/events, pg_get_triggerdef(oid, true), pg_get_functiondef unless pg_catalog.
 MySQL/MariaDB mysql/triggers.go: information_schema.TRIGGERS, SQL rebuilt without DEFINER
 (ORDER BY ... ACTION_ORDER). SQLite sqlite/triggers.go: sqlite_master sql + triggerShape (no
 timing = BEFORE; view triggers left out). Conformance Triggers: reads timing/events, then
 recreates each from its SQL (+ Function) in a fresh db and checks both fire (MySQL fixture has a
 BEGIN...END body with two statements). Mutants killed. View triggers (INSTEAD OF) not read.
 Step 2 DONE (Structure Triggers section; user approved 2026-12-04 with "Runs log_book_change()"):
 TriggerList below "Keys, indexes and checks": name + "TIMING EV OR EV" caption, SqlCode of the
 CREATE TRIGGER, Postgres function in a <details> "Runs <name()>" (functionName parses EXECUTE
 FUNCTION|PROCEDURE from the trigger SQL); "No triggers." when none. web Table.triggers/Trigger.
 Screenshot harness: scratch PG container nq-pg-shots on :55432 + bin/nexusql HOME=scratch :7520,
 connect via /api/connect then open the project from / (studio needs the UI connect flow).
 NEXT: step 3 SQL export recreates triggers (+ PG functions, deduped; MySQL BEGIN..END bodies
 must survive sqlscan.Split); step 4 other formats keep them as comments.
 Step 3 DONE (SQL export): export.Table.Triggers; SQL() ends with triggers after views
 (sqlWriter.triggers: each PG function once, before its first trigger; statement() ends each in
 one ';'). TableSQL (Structure CREATE statement box) adds the table's triggers. MySQL dialect
 TriggerDelimiter: a compound trigger gets "-- The mysql command-line client needs this between
 DELIMITER // and //." (sqlscan.Split already keeps BEGIN..END whole). Export fixtures gained
 triggers (PG: one function, two triggers; MySQL compound; SQLite); SQL round trip compares them.
 dbtest declared() drops triggers for ORM wants. export/trigger_test.go for TableSQL.
 Step 4 DONE: triggerNote (export/sql.go) appends "<comment> <Format> cannot declare triggers;
 create them in a migration:" + the SQL export's trigger statements, line-commented, to Prisma,
 DBML, Drizzle, TypeORM, GORM (//) and SQLAlchemy (#); Kysely and Mermaid untouched. Goldens for
 all dialects + mariadb updated; export-check + mariadb-check green. README limits + v1 checklist
 updated. TRIGGERS COMPLETE on feat/triggers (not merged/pushed). Possible later: GORM/SQLAlchemy
 could run triggers for real, as they run views; triggers on views (INSTEAD OF) not read.
feat/triggers merged + pushed 2026-12-04 (fd5868a), CI green; not tagged (next release 0.7.0 when user asks). User's UI fixes come next as separate work.
RELEASE v0.7.0 notes docs/releases/v0.7.0.md (triggers); user asked 2026-12-04.
v0.7.0 released 2026-12-04 (953ca20). All merged branches deleted (user asked); only main. User: UI fixes later (separate). Next: v1 checklist, -expose security review.
-EXPOSE SECURITY REVIEW (2026-12-04). Sound: 256-bit token per run, constant-time compare, ?token=
 swapped for an HttpOnly SameSite=Strict cookie + 303; Host allowlist (DNS rebinding) without a
 token; Origin check on writes; JSON bodies capped (MaxBytesReader); -sqlite-dir resolves symlinks
 and the console refuses ATTACH / VACUUM INTO whenever files are confined (NoFiles or FileRoot).
 FIXED on fix/security-headers: no anti-framing headers, so any site could frame the token-less
 local studio and clickjack it; guard now sets X-Frame-Options DENY, CSP frame-ancestors 'none',
 nosniff, Referrer-Policy no-referrer on every response (test covers refused ones too).
 OPEN, user decisions: (1) -expose is plain HTTP: token and data cross the network unencrypted
 (options: -tls-cert/-tls-key flags, or document SSH tunnel / reverse proxy). (2) local mode has
 no token: another user on the same machine can reach 127.0.0.1 and use saved projects
 (Jupyter-style always-on token would fix it, at a UX cost).
SECURE BY DEFAULT (feat/secure-by-default; user: "why not make it secure by default"). Step 1 local
 token: every run needs a token, kept in ~/.nexusql/token (0600, repaired if loose/garbage); local
 cookie Max-Age 400 days so bookmarks survive restarts; -expose makes a fresh token per run, session
 cookie; Host check now keyed on !Expose (not on token); NEXUSQL_ENV=development has no token (make
 dev unchanged). e2e writes a known token into its HOME and sends it as Bearer. Step 2 NEXT: -expose
 always HTTPS (user cert via -tls-cert/-tls-key, else a kept self-signed one in ~/.nexusql, print
 its SHA-256 fingerprint).
 Step 2 DONE: -expose is HTTPS only (plain HTTP gets 400). -tls-cert/-tls-key use the user's cert
 (also locally); else a self-signed ECDSA P-256 cert (825 days; localhost, hostname, loopback and
 interface IPs) kept in ~/.nexusql/tls (0600), remade when unreadable or within a day of expiry;
 no home dir -> in-memory cert. Banner prints "certificate SHA-256 ..."; token cookie Secure over
 TLS. Local mode without flags stays plain HTTP on loopback.
v1 checklist: security review ticked, -tls-cert/-tls-key added to the frozen flags (docs/v1-security).
TOKEN PAGE (feat/token-page): a browser GET without/with a wrong token gets an HTML 401 page (where the link is; local: ~/.nexusql/token; exposed: new link each run); API keeps plain text. Not merged yet.
MYSQL TABLE COLLATION (feat/token-page branch, second commit): column collations now compared to the
 database default (SCHEMATA), not the table's, so a column inheriting a table's own collation reports
 it (all formats lost it before); db.Table.Collation read when != database default, SQL export writes
 ") COLLATE x;". ORM round trips ignore the table default (dbtest declared()). Fixture: audit_log
 COLLATE utf8mb4_bin. MySQL, MariaDB 10.11/11.4, export-check green. Checklist ticked.
RELEASE v0.8.0 notes docs/releases/v0.8.0.md (secure by default + table collation).
AUTO-OPEN (fix/auto-open, user found printed token link bad UX): local start opens the browser with the token, banner shows plain URL + 'opened in your browser'; -browser=false shows the token link; exposed/dev open only for a file; token page local copy points to ~/.nexusql/token. RELEASE v0.8.1.
SEQUENCES step 1 (feat/sequences): Postgres standalone sequences (no pg_depend 'a'/'i' owner) read into
 Schema.Sequences; Field.Sequence marks a column whose nextval default draws from one; export.Build
 turns its AutoGenerated off so every format keeps the default instead of serial. SQL export writes
 CREATE SEQUENCE (all settings) before the tables; ORM formats get SQL comments (sqlNotes, which
 replaced triggerNote). ORM round trips drop sequences (declared()). Fixture: order_no. Session was
 cut off mid-mutation-run once: HANDOFF got NUL bytes (stripped), source was intact; mutants rerun.
 Step 2 NEXT: MariaDB sequences.
SEQUENCES step 2 (feat/sequences): MariaDB sequences were listed as TABLES (8 internal columns);
 splitSequences takes them out, reads settings from each, and rewrites a default
 (nextval(`db`.`seq`)) to (nextval(`seq`)) + Field.Sequence so it recreates in any database.
 SQLDialect.NoCycle = "NOCYCLE" on MySQL (MariaDB refuses NO CYCLE). Fixture maria-only
 (order_no via cmp.Or(maria(...), "DO 0")). MySQL, MariaDB 10.11/11.4, export-check green.
 NOTE: zsh does not word-split $VAR; write mutation backups with explicit paths.
RELEASE v0.9.0 notes docs/releases/v0.9.0.md (sequences). Next: v0.10.0 = keys into other schemas (agree approach first), then v1.0.0.
RESUME HERE (2026-12-05): v0.10.0 = multiple PostgreSQL schemas. Found: DefaultSchema() is hard-coded
 "public" (postgres/schema.go), studio's schemaCache + identifier checks use only it, so an app in
 its own schema shows an EMPTY database and Supabase auth/storage are invisible. PROPOSED (awaiting
 user OK): schema switcher, one schema at a time (list schemas with tables; open on public, else the
 first with tables); everything follows the choice; keys into other schemas shown in Structure /
 details card ("-> auth.users.id") and kept as a commented ALTER TABLE in the SQL export. Backend
 first; show a comp of the switcher in the user's browser before UI. MySQL/MariaDB databases later.
SCHEMA SWITCHER (feat/schema-switcher; user OK'd 2026-12-05). Step 1: Provider.Schemas (Postgres:
 usable schemas with tables/views + public, no pg_*/information_schema; MySQL/SQLite nil = no
 switcher); ScriptOptions.Schema sets search_path "<s>", public for one console run and closes the
 session after, so it never leaks into the pool. Steps: 2 studio/API active schema, 3 keys into
 other schemas, 4 UI switcher (comp first).
 Step 2: studio schemaCache keeps the chosen schema per connection (reset only on a new
 connection; invalidate drops just the schema). Opens on the default if it has tables, else the
 first that has. Console runs with ScriptOptions.Schema when not the default. API: GET /api/schemas
 -> {schemas: [], active}; PUT /api/schemas/active {name} (must be listed, else 400). Next: step 3
 keys into other schemas, step 4 UI (comp first).
 Step 3: keys into other schemas / MySQL databases go to Schema.Outside (Relation.TargetSchema),
 not Relations (the diagram/seed/exports assume in-schema targets). SQL export: "-- Keys into other
 schemas; add them once those tables exist:" + commented ALTER TABLE ... REFERENCES "s"."t";
 ORM formats get it via sqlNotes. Studio filters Outside by IsUserTable. TS types added
 (SchemaList, SchemaName, outside, targetSchema). Next: step 4 UI (switcher + outside keys in
 Structure), comp in the user's browser first.
 Step 4: SchemaMenu (top bar, after the project; hidden under 2 schemas) via useSchemas
 (PUT then invalidate the connection's queries, clears the selected table). Structure lists
 Outside keys under "Points to" as schema.table, plain text. Fixes found on screenshots:
 GET /api/schema now sends db.Schema whole (outside + sequences were dropped; API Postgres
 test api_integration_test.go), overview plurals ("1 key"). Diagram details card does not
 show outside keys (not drawn). SCHEMA SWITCHER COMPLETE; v0.10.0 ready to release when asked
 (notes: schema switcher, keys into other schemas kept, sequences now reach the client).
 feat/schema-switcher fast-forwarded into main and pushed 2026-12-06; release notes
 docs/releases/v0.10.0.md written; tag v0.10.0 only when the user says release.
VIEW TRIGGERS (feat/view-triggers, 2026-12-06; user: "start with easier items", order: view
 triggers, seeder vs CHECK ranges, MySQL CALL result sets, then CLI freeze; app SQLite db later).
 db.View.Triggers; Postgres relkind 'v' + SQLite tbl_name matching a view (MySQL has none).
 Conformance ViewTriggers (INSTEAD OF INSERT recreated and run in an empty db). Export:
 allTriggers(m) = tables' then views', after the views; a view's TableSQL ends with its
 triggers; ORM notes include them. Structure lists a view's triggers only when it has some.
 Releases from here are 0.10.x patches until 1.0.0 (user, 2026-12-06).
 CLI FROZEN (2026-12-06): flags moved to defineFlags(fs)/usage(fs) in cmd/nexusql/main.go;
 frozen_test.go pins names, defaults, usage forms. Seeder vs CHECK backlog was already done
 (seed-checks, 2026-12-02). MySQL CALL result sets deferred: needs API + results UI (comp first).
CALL RESULT SETS (feat/call-result-sets, 2026-12-06; user: "I'll trust you", double-check asked).
 Comp .impeccable/mocks/workspace-sql-sets.html?state=sets. Revised after review: tabs share the
 result bar with Copy (no extra row), use the Tabs primitive (arrows/Home/End), each tab names its
 row count, Copy acts on the open tab, a new run opens on Result 1; one set = no tabs, as before.
 Backend: db.QueryResult.More (queryCapped loops NextResultSet; go-sql-driver already skips CALL's
 closing status set, checked on MySQL 8.4 + MariaDB 10.11/11.4). Each set capped alone; a cut set
 ends the reading (Cut() closes the connection). An error in a later set fails the run. studio
 ResultSet, API `more` (always an array). README limit removed; its stale "schemas other than
 public not read" line rewritten (switcher shipped in 0.10.0). ADR 0010 + checklist updated.
 Real screenshots (bin + mysql:8.4 container, scratch HOME): matches the comp in both themes.
 feat/call-result-sets fast-forwarded into main 2026-12-06 (user: "merge, push and release").
RELEASE v0.10.1 notes docs/releases/v0.10.1.md (CALL result sets, view triggers, CLI frozen).
V1 CHECKLIST DROPPED (user 2026-12-07: "i dont need v1 checklist or Readme on v1 ... what i want is a
 stable app"). docs/v1-checklist.md deleted; no README 1.x section. Remaining work: MySQL/MariaDB
 database switching (now, feat/mysql-databases), 400-table first render, NexusQL's own SQLite db,
 user UI fixes, Windows/macOS on real machines.
MYSQL DATABASES (feat/mysql-databases, 2026-12-07): the schema switcher now lists MySQL/MariaDB
 databases. provider.database = the URI's (DefaultSchema; resolveSchema falls back to it, no more
 SELECT DATABASE()). Schemas: information_schema.SCHEMATA (server shows only databases the user has
 a privilege on) minus information_schema/mysql/performance_schema/sys, with tables or views, plus
 the own one. QuoteTable always qualifies `db`.`t`; row estimates read the tables' own database;
 console runs `USE db` via SQLSession.Enter and closes that connection after (RunScript keeps a
 session only when opts.Schema == ""). Menu says "Database"/"Databases" for MySQL (top bar passes
 noun). Conformance Schemas now on MySQL (+ row count, system names), TestRowCountsReadTheTablesOwn
 Database (20k rows here vs 1 there). MySQL 8.4, MariaDB 10.11/11.4 green; screenshots checked.
UI ISSUES (fix/ui-issues, user 2026-12-07): 1 dark Read-only/Read-write switch lacks contrast and
 looks poor; 2 Export Copy / Wrap lines active states lack contrast (both themes); 3 md and small
 screens are bad. Cause of 1-2: every hover/pressed/selected state used bg-sunk, which in dark is
 DARKER than panel. Fix: tokens hover (fg tint 6%/8%) and selected (#fff / #2c3237); Segmented
 primitive (Access with lock/pencil icons, Export Include, Projects Where); toggles on = accent
 tint; Copied = relation. All hover/popup/highlight states moved to bg-hover; DESIGN.md updated.
 Next: 3 (comp first: 768 sidebar eats a third, search shrinks to "G…"; 390 broken).
 TOP BAR LEFT (user 2026-12-07: logo-to-schema part "is bad"; picked A from
 .impeccable/mocks/topbar-left.html, refined in topbar-left-v2.html, approved): logo 40px -mx-1.5;
 one context control (rounded-control, line border, p-0.5) holding ProjectMenu (provider mark +
 name; menu: current connection card with targetAddress + Connected, 5 most recent other projects
 via useConnect, All projects, New connection, Disconnect) and SchemaMenu (Layers icon, MySQL
 Database icon/noun; filter from 9 schemas; footer line). MenuItem brandIcon keeps logo colours.
 Mutation-checked (7 killed). Next: tablet/phone layout (comp .impeccable/mocks/responsive.html).
 RESPONSIVE (comp .impeccable/mocks/responsive.html): below 1024px (useMediaQuery NARROW) the
 tables sidebar is a left drawer (Dialog) opened by a "Tables · <table>" button by the view tabs,
 closes on pick; Ctrl+B toggles it; details card starts closed; search is an icon; Connected is a
 dot; access switch icon-only. Below 640px: logo hidden; status/access/theme move to a More (⋯)
 menu (access radio, theme, all projects); schema stays in the context control (deviation from
 the comp, which predates it); unchosen tabs icon-only; export formats become a Select and its
 actions icon-only; SQL dock stacks editor over results; details card is a bottom sheet; no minimap.
 e2e/narrow.spec.ts; canvas test at 1000px now opens the drawer. Next: user review on fix/ui-issues.
 Structure CREATE statement: Wrap uses the accent-tint pressed state and Copied turns relation green, as in Export.
 PRE-RELEASE PASS: phone seed footer stacks (summary full width, buttons right); project card
 name wraps its Connected badge; on touch (pointer-coarse) the project row's More menu always
 shows (Rename/Delete were hover-only). Guidelines review fixes: project switch failure toasts,
 drawer motion-reduce + overscroll-contain, schema filter placeholder/autocomplete, tab titles,
 touch-action: manipulation on controls.
 v0.10.2 notes in docs/releases/v0.10.2.md (MySQL databases + UI batch).
ADD & DELETE ROWS (feat/add-delete-rows, 2026-12-07; user picked it over CSV import, saved queries,
 schema compare). Step 1 backend: Provider.InsertRow(t, []ColumnValue) -> new row's PK map
 (Postgres/SQLite RETURNING, MySQL LAST_INSERT_ID for AUTO_INCREMENT else the given value; no
 values = DEFAULT VALUES / `() VALUES ()`) and DeleteRows(t, [][]KeyValue) in one transaction,
 ErrRowNotFound (all or none) when a key matches nothing. dbtest Insert + Delete groups and a Values
 insert round trip. studio.InsertRow/DeleteRows: read-only, views, unknown + generated columns,
 full keys (rowKey), MaxDeleteRows 500. API POST /rows/{t} -> 201 {key}; POST /rows/{t}/delete
 {keys} -> {deleted}. Mutation-checked. NOTE: an SQLite mutant that deletes outside the tx
 deadlocks (one connection): run provider mutants with go test -timeout.
 Step 2 UI (comp .impeccable/mocks/rows-add-delete.html, approved "ok good continue"): toolbar
 "Add row" opens NewRowPanel (sheet under the toolbar, bottom sheet on phones): a field per column
 saying what empty means (Automatic/Default/Computed/NULL), range hints, FK targets, enum/boolean
 Selects; a refusal naming a column marks + focuses it (SQLite names none). The new row is read back
 by its key and pinned on top, highlighted, until the table changes. Grid checkbox column (only
 writable tables with a PK; Space picks the focused row, checkboxes stay out of Tab order); the
 selection is scoped to page/sort/search/filters. DeleteRowsDialog lists key chips and each linking
 table's delete rule (deleted/cleared/defaulted/stops). GOTCHA: sibling components with the same
 key={table} left the panel's DOM orphaned (stuck on "Adding…"); DataView already remounts per table.
 e2e/rows.spec.ts. Merged to main + pushed d0cd492 2026-12-07.

CSV IMPORT (feat/csv-import, 2026-12-07; user picked it next). Step 0 fix: on Postgres a chosen
 id in an auto-numbered column left its sequence behind, so the next numbered row hit a duplicate
 key (Add row's "type one to choose it"). postgres/numbering.go catchUp setvals past MAX, never
 backwards (pg_sequence_last_value guard; Postgres-only test, SQLite reuses deleted ids by design);
 InsertRow runs it, the seed tx notes chosen fields and catches up once at Commit (the import path).
 MySQL/SQLite already do this (99bf3ca).
 Step 1 backend: studio.PreviewCSV (sniffs ; tab | or comma, drops a BOM, header + 20-row sample +
 row count, suggests a column per header by name ignoring case/punctuation, never a generated one)
 and studio.ImportCSV (Columns = target per CSV column, "" skips; empty cell = NULL and the export's
 ' formula guard is dropped, so an exported file imports back unchanged; one SeedTx, all or none;
 a refusal names the file line via csv FieldPos). No QueryTimeout, like seeding. API POST
 /rows/{t}/import/preview (raw CSV body) and /rows/{t}/import (multipart: options JSON part, then
 file), both 64 MiB (413). Multipart is CSRF-safe: SameSite=Strict cookie + Origin check (67c4d0c).
 Step 2 UI (comp .impeccable/mocks/csv-import.html, approved "ok good continue"): toolbar "Import
 CSV" (ghost, beside Export CSV; writable tables only) opens ImportCsvDialog: drop zone / file
 picker -> preview (file name, row count, separator Select that re-reads via ?delimiter=), one line
 per CSV column (header, first values, target Select; Skip; no generated columns; picking a column
 already used moves it), warning for required columns nothing feeds, refusal inline ("Nothing was
 imported"), toast + rows invalidated on success. Full-screen on phones. e2e/import.spec.ts. Merged to
 main + pushed 9b42a70 2026-12-07.

SAVED QUERIES (feat/saved-queries, 2026-12-07; user picked it next). Step 1 backend: ~/.nexusql/
 queries.json ({"version":1,"queries":[...]}), its own file so projects.json and its format stay
 untouched (older builds unaffected); created by the first save only (user's air dev runs on the
 real ~/.nexusql). projects.Queries: List by name, Save (empty id adds; names unique per project
 ignoring case; trimmed), Delete, DeleteProject; rereads the file each call (other NexusQLs); never
 writes over a newer format (ErrNewerQueries). studio.Config.Queries (nil opens the real file);
 SavedQueries/SaveQuery/DeleteQuery check the project; DeleteProject drops its queries. API
 GET/POST /projects/{id}/queries, PUT/DELETE /projects/{id}/queries/{queryID} (4adbd48).
 Comp .impeccable/mocks/saved-queries.html approved 2026-12-07. Step 2 UI: SQL dock header gets
 Saved menu (name + first SQL line), Save (Ctrl+S; asks a name first time, later writes back), and
 an open query's name chip (dot when edited; Rename/Save as new/Close/Delete). Opening replaces the
 editor with Undo in the toast. Ctrl+K has a "Saved queries" group (kind "query") that opens the
 dock via SqlDock openRequest. Phones: Clear hidden, the chip stands in for the SQL title.
 Shared MenuItem label got min-w-0 (long items now truncate). e2e/saved-queries.spec.ts. Merged to
 main + pushed 7b65cad 2026-12-07.

SCHEMA EDITING (feat/schema-editing, 2026-12-07; user picked it next). Comp .impeccable/mocks/
 schema-editing.html approved: New table (Structure overview, Ctrl+K) and Add column (table page),
 portable types with each dialect's name, SQL shown before it runs, no typed SQL in the form;
 rename/drop columns later. Step 1 backend: db/edit.go ColumnKinds (11), EditDialect (Types, bool
 literals, BackslashEscapes, ParenDefaults: MySQL text/json, AddRules), CreateTableSQL (single key
 inline, composite PRIMARY KEY line, FOREIGN KEY lines at the end: MySQL ignores inline REFERENCES),
 AddColumnSQL (PG/MySQL: ", ADD FOREIGN KEY"; SQLite inline REFERENCES; SQLite refuses UNIQUE, time
 default, referencing default, NOT NULL without default). Auto number only as the sole key; a
 referencing column takes the key's NativeType. Provider.Editing() per dialect. Studio Editing/
 CreateTable/AddColumn(run bool): names trimmed, <=63, no control chars, unique ignoring case
 (tables+views: 409); references must be a single-column PK or unique; runs via ExecuteScript with
 the console schema, read-only refuses running (preview ok), schema cache invalidated. API GET
 /schema/editing, POST /schema/tables[/preview], POST /schema/tables/{t}/columns[/preview].
 dbtest Editing on SQLite, PG 18, MySQL 8.4, MariaDB 10.11/11.4. Committed 6119115.
 Step 2 UI: features/schema-edit (NewTableDialog, AddColumnDialog, column-controls TypeSelect/
 DefaultControl/KeyMenu, lib/columns drafts + addColumnNote, useDdlPreview debounces [enabled, spec]
 as text). New table on the Structure overview, the empty-database screen and Ctrl+K (left out while
 read-only); Add column on a table page (not views). Locked buttons stay visible, aria-disabled,
 reason in a tooltip and a toast on press (phones). Taken names said at once (aria-live); database
 refusal kept in the dialog (role=alert); no outside-click dismissal (forms would be lost). After a
 change: toast, schema + row counts invalidated, new table opens in Structure. Select items take a
 mono `detail`. Tests: schema-edit.test.tsx, structure-view edit test, e2e/schema-editing.spec.ts;
 UI mutants all caught. 455289f. User found no way back from a table to the Structure overview
 (where New table lives): "All tables" link above a table's or view's name (real href, taller on
 touch). 6e900ea.
 EDIT TABLE (user rejected the ⋯-menu comp schema-delete.html; approved .impeccable/mocks/
 schema-edit-table.html: Edit table replaces Add column, opens the New table form filled in; rename
 by editing a name, trash marks a delete (undo), new rows add; one Apply; Delete table… in the form,
 refused while other tables point to it, typed name when it has rows; no CASCADE, not in Ctrl+K).
 Step 1 backend: db RenameColumnSQL/DropColumnSQL/DropTableSQL, DropBlocked (PK, pointed to, then
 DropRules: SQLite Unique/Indexed/OwnReference/Checked, MySQL+MariaDB OwnReference/Checked, PG none),
 TransactionalDDL (PG, SQLite). SQLite drops an inline REFERENCES but not a FOREIGN KEY line, which
 introspection can't tell apart: OwnReference stays on. InStatement is now *db.StatementError (same
 text). Studio TableEditing (locked columns + pointedToBy), AlterTable (deletes, renames, adds; a
 rename onto a column still there, swaps too, is refused; BEGIN/COMMIT around 2+ on atomic dialects,
 a failed session rolls back; refusals say "nothing was changed" or "k of n changes ran"), DropTable;
 AddColumn removed (client addColumn posts {adds:[spec]} to /changes until the form lands). API GET
 /schema/tables/{t}/editing, POST .../changes[/preview], .../drop[/preview].
 Step 2 UI: EditTableDialog (existing rows: name field, facts as text, trash/undo/locked-with-reason
 on press; "was X"/"deleted" tags in the Key cell, facts line on phone; new rows = NewColumnRow shared
 with New table), notes (row loss, dialect drop limits, add limits, non-atomic), DropTableDialog
 (typed name when rows > 0, pointing tables listed + Delete off). AddColumnDialog + api.addColumn gone.
 e2e covers create, rename+add, delete column, delete table, read-only. Next: ask before merging.
 View tabs bar: overflow-y-hidden (tabs' -mb-px underline made it scroll 1px vertically).
 GATES (user, 2026-12-07): only checks touched by a change per commit; `make full-check` once before
 merge/push/tag/release (build, then Go integration || web unit, then e2e alone; ~5 min; e2e 2 min since
 the helper connects through the API and traces only on retry). MariaDB is
 CI's matrix; tag/release waits for CI green. Parallel e2e with containers fails on 4 cores (tried).
V1.0.0 (user 2026-12-08: "now we are ready for v1"; v0.10.2 = be062ba was the last patch). Notes
 docs/releases/v1.0.0.md (rows, CSV import, saved queries, schema editing, back link, PG numbering,
 tabs scrollbar). The user tags. Own SQLite store DROPPED: projects.json and queries.json already
 reread on every call, so other instances' saves aren't lost; only same-millisecond saves race.
 RELEASED v1.0.0 2026-12-08 (tag on c2a06d7; user asked me to tag). Merged branches deleted (user).
 release.yaml ci-passed job: waits (30s polls, 6h cap) for ci.yaml's push run on the tagged commit;
 fails if CI failed/cancelled or never ran (5 min grace). Tested locally on passed, failed, unknown.
COLUMN CHANGES (feat/column-changes, 2026-12-08; user picked "finish schema editing"). Comp
 .impeccable/mocks/schema-edit-columns.html approved ("ok continue"): existing columns get type
 (first option "keep"), Required, default, key; changed controls outlined + "was …"; Indexes section
 (add/drop, unique); SQLite column facts stay text with the reason (user: rebuild LATER, own step).
 Step 1a backend: db.ChangeRules{Columns, WholeColumn, TypeUsing, DropForeignKey} (PG: in place,
 USING col::type, DROP CONSTRAINT; MySQL/MariaDB: one MODIFY COLUMN restated by export.ColumnSQL,
 the CREATE TABLE column writer pulled out, so collation/comment/ON UPDATE stay; SQLite: none).
 db.ChangeColumnSQL (kindOf picks how a default is written), DropForeignKeySQL, AddForeignKeySQL.
 studio ChangeSpec.Changes []ColumnChangeSpec{Column (pre-rename name), Kind, Required, Default,
 Reference (adds or replaces), DropReference}; order deletes, renames, changes, adds; per column:
 drop old reference, type/required/default, new reference. Refused before the dialect check: nothing
 to change, twice, deleted, reference set+drop, drop without one, multi-column key, type of a
 referencing column or one other tables point to, SET NULL on required; then SQLite "can't change a
 column in place". EditingInfo.change.columns tells the UI. TestColumnChanges (integration) on PG,
 MySQL and MariaDB 11.4. Mutation-checked (784ddbf).
 Step 1b backend: Table.UniqueKeys []UniqueKey{Name, Columns, Constraint} beside Unique, same order
 (PG: pg_constraint contype u; SQLite: index_list origin "u"; MySQL can't tell, DROP INDEX drops
 both). ChangeRules DropIndexOn (MySQL), DropUniqueConstraint (PG CONSTRAINT, MySQL INDEX, SQLite ""
 = a declared UNIQUE stays until a rebuild). db CreateIndexSQL, DropIndexSQL (PG schema-qualified),
 DropUniqueSQL. ChangeSpec.DropIndexes (indexes and unique keys by name) run first, AddIndexes
 {name, columns as the table will have them, unique} last; a dropped index frees its columns for
 DropBlocked and its name. Refused: unknown, twice, no name/columns, missing or repeated column,
 name taken in the schema, two of one name, a key other tables point to (uniqueLocked), SQLite's
 declared UNIQUE. TableEditing.lockedIndexes says why. Conformance "names unique keys…" on all five;
 TestIndexChanges (SQLite, runs); TestColumnChanges drops a declared UNIQUE on PG/MySQL. Mutation-
 checked (650a594).
 Step 2 form: lib/columns.ts ExistingRow {kind ("" keeps), required, default, unique, references, was}
 from existingRows(table, relations); columnKind/currentDefault read the field (literal unquoted and
 uncast, true/false, now); changeSpec(table, rows, adds, indexes) sends only what differs, on new
 names; unique on/off = addIndexes table_col_key / dropIndexes key name; refusalNote warns per column.
 IndexDraft/indexRows (indexes + many-column unique keys), indexName table_cols_idx|_key cut to 63.
 existing-column.tsx: EditableColumn (keep-type select, locked by a reference or pointing tables;
 CHANGED outline + "was …" line per control) and FactsColumn (keys, autoGenerated, generated, and
 all of SQLite, with the note). index-list.tsx: drop/undo/locked why; new index name follows its
 columns until typed; renames/deletes of columns follow into new indexes. e2e adds/drops an index on
 SQLite. Shots: d18-harness/schema-edit.config.ts (+ throwaway postgres:18 on 55432) → schema-edit/.
 Base UI resets an unlisted controlled Select value (masks the kind-reset mutant; explicit reset kept).
 Merged + pushed 810cf7e. CI failed on it: export round-trips (export, mariadb jobs) compared
 uniqueKeys, which ORMs name their own way (GORM uni_users_email). dbtest comparable() now drops
 UniqueKeys; Unique sets still compare. make full-check now ends with export-check (it missed this).

SCHEMA COMPARE (feat/schema-compare, from main e8da7bc, 2026-12-09). User chose: compare two
saved projects (the open one = "here", another = "there"), read-only. Plan: 1 db.Compare (pure);
2 read the other project's schema beside the open connection + API; 3 UI (comp first); 4 later:
SQL to make one side match. Step 1: internal/db/compare.go Compare(here, there) SchemaDiff
{tables, views, enums}, only what differs, by name. Columns: type (case-insensitive), required,
default, computes. Keys as text: primary key, unique sets, references (matched by source columns,
so target/on delete changes show as both), indexes and checks matched by shape (names ignored,
environments name them differently). Not compared: column order, comments, sequences, triggers.
Mutation-checked (8034b36). Step 2: studio.CompareWith(ctx, id, schema) opens the project on a
connection of its own via dial (factored out of connect; never creates a SQLite file), lists its
schemas, reads schema or openingSchema (factored out of schemaCache.pick), closes, diffs the open
schema against it. GET /api/projects/{id}/compare?schema= → {there {id,name,provider}, schema,
schemas ([] when one per connection), diff}. Unknown project 404, unknown schema 400, unreachable
400 with the scrubbed connect error. The open connection is untouched (63dcf25).
Step 3 UI (comp .impeccable/mocks/schema-compare.html approved): features/compare CompareView, a
workspace view between Structure and Export (?view=compare&with=<id>&withSchema=); nothing is read
until a project is picked (no surprise connections). Coral dot = here, ring = there; differing
column facts marked (factParts, "no default"/"not computed" when absent), keys that differ marked
whole, view SQL side by side unmarked. States: choose, reading, error + Try again, same schema,
no other project (link /projects). compareQueryOptions under the schema key, staleTime Infinity.
e2e/compare.spec.ts; shots d18-harness/compare.config.ts → compare/. NEXT: step 4 (SQL to match)
is later. Merged + pushed with release notes; RELEASED v1.1.0 2026-12-09 (user asked: minor, new features).

### Compare step 4: SQL to match (feat/compare-sql, user chose it 2026-12-09)
Script makes the OPEN project match the other (open the other project to go the other way); the
other side is only read. 4a internal/migrate.Match(here, there, quoter, EditDialect, Exporter) →
Script{Statements, Skipped, Deletes}, built on there's exact definitions (export.TableStatements,
ForeignKeySQL, EnumSQL, ColumnType/ColumnSQL; db.MatchColumnSQL for in-place changes). Order:
views redone (differ, one-sided, or reading a table whose columns change/go, transitively) drop;
references drop, then indexes/unique keys; here-only tables drop (pointing ones first); enums;
new tables; per table drop/change/add columns; indexes; foreign keys; views; dropped enums.
Skipped (with why): SQLite column changes + references (table rebuild), checks, primary keys,
computed-expression changes, enum values not appended, keys into other schemas, migration tools'
tables. db.Keys/PairKeys/Pair/Differs exported from compare.go for this. Conformance
dbtest/match.go: create-all, delete-all (Export fixture), a changes case, limits; applies the
script and expects Compare to be empty on all three (2d7d0a3).
4b studio.MatchWith(id, schema, run, expect) → Matching{SQL, Skipped, Deletes}; SQL wrapped in
BEGIN/COMMIT where DDL is transactional; run refuses (409) unless expect == the SQL it writes now,
so nothing unseen runs if either schema changed; different database kinds refused (400).
readThere shared with CompareWith. API GET /projects/{id}/match?schema= and POST {schema, sql}
(201). Integration TestMatchWithPostgres: runs in the shown schema (app), not public.
4c UI (comp .impeccable/mocks/compare-sql.html approved: "do it make look good"): Compare view
gets a Differences | SQL to match switch (?match=sql); MatchPanel: what it deletes with row
counts + a tick before Run, "Not done here", the SQL (SqlCode) with Copy, Run on <here> (read-only:
copy only). A failed run re-reads the SQL: changed → "A schema changed since…" and the tick resets,
else "Didn't run: <reason>". Done: "<here> matches <there>" only when nothing is left, else "Ran N
statements on <here>" + what's left. Different kinds: no SQL, said why (client-side check).
Fixes found by the shots: a UNIQUE constraint only there got SQLite's internal index name
(sqlite_autoindex_*), now <table>_<cols>_key for constraints; one note per changed reference on
SQLite; differences listed as a sentence. e2e/compare.spec.ts runs it; shots compare/sql-*.png.
FIXED hydration mismatch in Compare under next dev (it read the project name from sessionStorage
during the first render): useMounted, as top-bar does. Dev check d18-harness/compare-dev.spec.ts
(dev.config.ts; rsync web/src to webdev/src first; dev.config now passes -browser=false;
hydrate-dev.spec.ts still uses the old connect form, which Home v2 replaced).
Merged to main + pushed 2026-12-09 (user asked; full-check green). Later: SQLite table rebuild.

### Plan to v1.2.0 (user, 2026-12-09): 1 SQLite table rebuild, 2 SQL to match changes checks and
primary keys, 3 SQL to match removes/reorders enum values, then release v1.2.0 (minor).

### SQLite table rebuild (feat/sqlite-rebuild, 2026-12-10)
Step 1 (SQL to match): EditDialect.Rebuild (SQLite only): KeysOff/KeysOn PRAGMA foreign_keys
run outside the transaction (Script.Before/After; studio wraps BEGIN/COMMIT between; a write
session's connection is discarded after, so OFF can't leak), KeyCheck = temp table
rows_pointing_nowhere (n CHECK n = 0) fed by pragma_foreign_key_check('<table>'). migrate:
needsRebuild = a column's facts, a reference, a check, the primary key or a UNIQUE written into
the table differ (indexes, column adds/drops stay in place); rebuild = CREATE "nexusql_new_<t>"
from there's export definition, INSERT the shared non-computed columns, DROP, RENAME, there's
indexes, here's triggers, key check; views over rebuilt tables are redone. Conformance
Rebuild/RebuildRefused/RebuildBrokenKey (SQLite; others skip). SQLite's "Not done here" for
these is gone; checks and primary keys on SQLite now match too.
Step 2 (Edit table): EditingInfo.rebuild; change.columns is true on SQLite. AlterTable runs
index drops + column deletes in place, then migrate.RebuildTable (studio/rebuild.go builds the
before/after shapes from the spec; changes name columns by their old names), then renames, adds
and new indexes in place, so SQLite's RENAME COLUMN rewrites views/indexes/triggers (a rebuild
recreating views from old text broke a view over a renamed column). PRAGMAs wrap BEGIN/COMMIT.
Form note: "SQLite changes a column by copying <t> into its new shape...". e2e schema-editing
(SQLite Required change) and compare (books.title now rebuilt, ends on "Same schema").
ITEM 1 (SQLite rebuild) DONE.

### SQL to match: checks and primary keys (feat/match-keys, 2026-12-10)
ChangeRules gains DropPrimaryKey (MySQL DROP PRIMARY KEY; Postgres drops Table.PrimaryKeyName,
new, from the index query), SwapPrimaryKey (MySQL drops + adds in one ALTER so an auto number
stays keyed, done in the add phase) and DropCheck ("CONSTRAINT" on both). Checks drop with the
keys and add after columns, keeping there's name. Every table's references now drop before any
key; references into a table whose primary key moves are dropped and added again even when the
same (else the key can't go). Conformance MatchKeys (all dialects; SQLite via rebuild). MySQL
ignores column-level REFERENCES: fixtures use FOREIGN KEY (...).

### SQL to match: enum values (feat/match-enums, 2026-12-10; Postgres enum types only)
Values added with the old ones kept in order: ALTER TYPE ADD VALUE ... AFTER the one before
(BEFORE the first old value when it leads). Lost or reordered values: the enum is made anew:
RENAME TO nexusql_old_<e>, CREATE TYPE, each here column of it (arrays too) DROP DEFAULT, TYPE
<e> USING col::text::<e>, SET DEFAULT there's (same type only; else the columns phase sets it),
DROP TYPE the old one; views over those tables are redone. A row holding a value there lacks
fails the run and the transaction leaves everything as it was. Tests: postgres
match_integration_test.go (TestMatchRemovesAndReordersEnumValues, TestMatchRefuses...).
ITEMS 1-3 DONE.

### SQL to match: computed columns + dead notes (feat/match-computed, 2026-12-10)
A column whose formula differs, or that turns computed or plain, is dropped and added again;
keys on it (index, unique, check naming it, reference from it) are redone (redo(name, k)), views
over it redone. Deletes lists it unless it was computed (values come back from the formula); the
SQLite rebuild now lists a plain column turning computed too (was silently lost). Removed notes
no database reaches: reference/inline "needs the table rebuilt", unique "no name", column
"needs the table rebuilt" (SQLite rebuilds; all three name unique keys). Conformance
MatchComputed (MySQL: LINES is reserved, fixture uses items).
Branches stacked, none merged: feat/sqlite-rebuild -> feat/match-keys -> feat/match-enums ->
feat/match-computed. NEXT: release v1.2.0 when the user calls it: full-check, merge, notes in
docs/releases/v1.2.0.md, tag after CI green.

### v1.2.0 prep (2026-12-10)
Full check run 1: three long edit-table form tests timed out at 5s under load (1-2s alone);
they get 15s. Run 2: export-check failed: Table.PrimaryKeyName (item 2) differs in round trips
(TypeORM names PKs PK_<hash>); comparable() blanks it like UniqueKeys. Rest of run 2 green;
export-check re-run alone green.
Release notes docs/releases/v1.2.0.md (SQL to match, SQLite rebuild). NEXT: merge to main, push,
tag v1.2.0 after CI green (each on the user's word). After: user picks from schema snapshots
(recommended), migration files, query plans, data dump, compare data; comp first.
RELEASED v1.2.0 2026-12-10 (tag on e079b54, CI green incl. MariaDB, 6 assets). main = e079b54.

### SCHEMA SNAPSHOTS (feat/schema-snapshots, 2026-12-11; user approved comp
.impeccable/mocks/compare-snapshots.html, "polish the UI a bit")
Step 1 backend: projects.Snapshots: ~/.nexusql/snapshots/<project>/<id>.json ({version, snapshot
meta, schema as raw JSON}; folders 0700, files 0600; ids must match [A-Za-z0-9_-]{1,64} so none
names a path outside; names unique per project, case aside; newest first; a newer version's file
is left out of List and refused by Get). Made only by the first snapshot. Studio: Snapshots,
TakeSnapshot (open project only: its URI must be the connection's; records the shown schema),
DeleteSnapshot, CompareSnapshot/MatchSnapshot (compare/match split from CompareWith/MatchWith;
refused when the open schema isn't the one it was taken of). DeleteProject removes its folder.
API: GET/POST /projects/{id}/snapshots, DELETE .../{snapID}, GET .../{snapID}/compare,
GET+POST .../{snapID}/match.
Step 2 UI: Compare header "compared with" select grouped (Snapshots of <here>, clock icon,
Intl date; Other projects); Take snapshot button + popover (name prefilled with the date) and
Ctrl+K "Take snapshot" (switches to Compare; workspace owns the open state, header anchor by
ref); nothing chosen = intro + snapshot table with Compare/Delete (asked in the row, Keep
returns focus); no projects and no snapshots = "Nothing to compare with yet". Snapshot chosen:
"now"/"added since"/"gone since"/"not there yet", "SQL to go back", "Go back on <here>",
Delete snapshot in the header (asked in place). Address: ?snapshot=<id>. Shared: Select items
take group/icon/note; Button variant ghost-danger. README Compare row updated.
NEXT: merge when the user asks (make full-check first).
MERGED feat/schema-snapshots into main 2026-12-11 (ff to 741dccc, full-check green); pushed, CI green incl. MariaDB, macOS, Windows.

### MIGRATION FILES (feat/migration-files, 2026-12-11; user approved comp
.impeccable/mocks/migration-files.html: Download migration beside Copy, popover with tool
goose/dbmate/golang-migrate/Plain SQL, name, file names, down count)
Step 1 backend: studio.Migration{Up, Down Matching}; MigrationWith/MigrationSnapshot; Down is
migrate.Match with the sides swapped (Schema carries no schema name, so swapping is safe);
match() split into matchable() + script(). Round trips tested: SQLite (studio) and Postgres
(enum remade, computed column, reference). runChanges' statement count now from sqlscan.Split;
the partial-run message ("1 of 2 changes ran") gained its first test (MySQL; an empty MySQL
database opens on another with tables, so the test pins each with SetSchema).
API: GET /projects/{id}/migration?schema=, GET /projects/{id}/snapshots/{snapID}/migration.
Step 2 UI: Download migration (ghost, beside Copy; "Migration" on phones) opens a popover:
Base UI radio group goose/dbmate/golang-migrate/Plain SQL (remembered in localStorage
nexusql.migration-tool), name (fileSlug), file names, "Down undoes it: N statements", warn when
down skips something. Files built in lib/migration.ts: header comment, skipped as "-- Not done
here:" lines, goose NO TRANSACTION / dbmate transaction:false since the SQL has its own BEGIN.
e2e downloads a dbmate file from a snapshot. README Compare row updated.
NEXT: merge when the user asks (make full-check first).
MERGED feat/migration-files into main 2026-12-11 (ff to 8b73699, full-check green); pushed, CI green incl. MariaDB, macOS, Windows.
FIX mysql opening database (fix/mysql-opening-database, 2026-12-11, user approved): an empty
MySQL database opened on another database on the server with tables, and console CREATE TABLE
/ New table landed THERE (reproduced). Provider gains ChosenSchema() (MySQL: the URI's
database, which a MySQL URI must name; Postgres/SQLite ""); openingSchema(list, provider)
opens on it, else default-with-tables, else first with tables (Postgres unchanged). Compare's
readThere uses the same rule. Interface comments corrected. TestMatchPartlyRunMySQL's
SetSchema workaround removed. Not merged.
MERGED fix/mysql-opening-database into main 2026-12-11 (ff to c73416c, full-check green); pushed, CI green (MariaDB 11.4 needed one rerun: proxy.golang.org download error).

DATA DUMP (feat/data-dump, 2026-12-11). Comp .impeccable/mocks/sql-data.html approved: "SQL data"
format in Export (Data only / Schema and data, existing table scope, preview 20 rows a table,
Download streams every row, Copy preview). Plan: (1) dump writer, (2) streaming download route,
(3) Export UI.
Step 1 DONE: internal/dump Write(ctx, w, provider, schema, exporter, Options{Schema, Limit, Batch}):
tables in seed.Order, generated columns left out, multi-row INSERTs paged by key (offset when no
key), "-- N more rows in the download" when limited, Literal(d, field, value) from FetchRows values.
Per dialect EditDialect.Dump (DumpRules): PG BEGIN/COMMIT, OVERRIDING SYSTEM VALUE for ALWAYS
identities, setval catch-up after a full table, KeysOn (seed.Later keys written NULL then UPDATEd);
MySQL keys off + UTC zone, restored after (mysqldump style), X'' bytes; SQLite pragma off, BEGIN.
db.StringLiteral shared with defaultLiteral. Conformance Dump: round trip into an empty db on all
three (vals, identities, self-reference across batches, keyless table, PG arrays/interval,
SQLite storage classes). Mutants: equivalent survivors only (loop guard, offset-vs-keyset).
Step 2 DONE: studio.Dump(ctx, DumpQuery{Tables, Schema, Limit}) validates (connection, tables via
Subset -> ErrInvalid) and returns the writer; GET /api/dump?tables=&schema=&limit=&download=1
streams application/sql (download=1: attachment data.sql), lifts the server write deadline for the
response, and ends a failed stream with a one-line "-- NexusQL stopped here" comment.
Step 3 DONE: Export lists "SQL data" (client-side format id "data", after SQL DDL; Rows3 icon,
amber tile). Data only / Schema and data switch, the include scope, preview of the first 20 rows
a table (GET /api/dump?limit=20, refetched on view), header "N tables · (about) M rows" from row
counts, Copy preview, Download = link to /api/dump?download=1 (the token cookie carries it; e2e
adds that cookie since its Authorization header doesn't ride browser downloads). Toast says
"Downloading" for the stream. e2e: preview stops at 20, download holds all 25 rows + CREATE.
FEATURE COMPLETE on feat/data-dump, not merged.
MERGED feat/data-dump into main 2026-12-11 (ff to d99663f, full-check green).

### QUERY PLANS (feat/query-plans, 2026-12-11)
Comp .impeccable/mocks/query-plans.html v2 approved ("step it up"): verdict sentence with a fix
written into the editor (never run), own-share cost ribbon, selected step highlights its SQL
(coral), measured mode flags guesses off by 10x (ANALYZE action), before/after delta on
re-explain, SQLite steps only, Raw. Plan: (1) plans from each database, (2) studio advice + API,
(3) dock UI.
fix(console): sqlscan now reads MariaDB's ANALYZE SELECT/INSERT/... as returning rows (the
console showed nothing for it); ANALYZE TABLE and Postgres ANALYZE unchanged.
Step 1 DONE: db.Plan/PlanStep (op, table/alias, index, filter, detail, fullScan, rows, cost,
actual, loops, time = every run) and Provider.Explain(ctx, stmt, {Measure, Schema}), built on each
ExecuteScript, always read-only (measuring a write is refused by the database). Postgres EXPLAIN
(FORMAT JSON[, ANALYZE]) (raw: text form, or the JSON when measured: it ran once); MySQL FORMAT=TREE
/ EXPLAIN ANALYZE (a Filter's condition goes to the table scan under it; prints aliases only);
MariaDB tabular EXPLAIN / ANALYZE (no costs, r_rows); SQLite EXPLAIN QUERY PLAN (steps only,
ErrCannotMeasure, raw drawn like the sqlite3 shell). Conformance Plans + parser unit tests from
recorded output; MariaDB 11.4 run locally once (new MariaDB-only parser). Mutants all killed.
Step 2 DONE: internal/plans: Resolve (aliases -> tables of the schema, from FROM/JOIN/comma) and
Advise -> one Advice {kind index|stale|small, step path, table, column, SQL for the editor, own
share (cost, or time when measured, less inputs), tableRows, rows kept, guess/got}. Order: index
(full scan of a table >= 10,000 rows, a filter column from the step's filter else the WHERE, no
index/unique/PK already leading with it; name avoids clashes), then stale (measured, 10x off over
>= 100 rows; dialect Plans.Statistics), then small (largest table < 10,000 read whole).
EditDialect.Plans {Measure, Statistics} (json "-"). studio.Explain(ExplainQuery{SQL, Measure}):
one statement, not an EXPLAIN/ANALYZE, reads only when measuring (clear messages); console
schema; row counts of the tables read. POST /api/explain {sql, measure} -> plan + advice +
canMeasure. Mutants all killed (comma joins found by a test).
Step 3 DONE: the plan in the SQL dock. Explain beside Run (Ctrl+Shift+Enter; honours the
selection); the right pane shows the last thing asked for (rows or plan). PlanPane: verdict
sentence (lib/plan.ts verdict from the advice) with a fix that is written under the statement,
selected, never run; "Cost a -> b since the last Explain" per statement; ribbon of own shares
(cost, or time when measured; hot step amber, chosen coral); steps listbox (arrow keys) whose
chosen step lights its table, conditions, ORDER BY or GROUP BY in the editor (mark.sql-here);
Run and measure / Estimate only when the database can; Raw with Copy. Fixes found on the real
render: costs now cover every expected run (inner side of a nested loop x outer rows, PG + MySQL);
PG parallel sections time per process (Gather workers + leader); PG filter no longer doubled;
SQLite keeps its own words (no lowercasing) and Raw is drawn from its rows; aliases are read
apart from names ("b.title, a.name FROM books b" missed books). e2e console.spec explains, writes
the index, runs only it, explains again.
MERGED feat/query-plans into main 2026-12-11 (full-check green).

### COMPARE ROWS (feat/compare-rows, 2026-12-12; comp .impeccable/mocks/compare-rows.html approved)
Step 1 DONE: internal/rowdiff.Compare pairs rows of every table both schemas share by primary
key (else a required one-column unique key on both sides). Hash join, not merge: there's rows
as key -> hash, here streamed against it, a second read of there for the rows that differ, so
sort order (collations) never makes false differences and memory is ~60 MB per million rows.
Columns on one side only or computed on either are not compared (NotCompared). Left out with a
reason: no key, keys differ, over Config.CompareRowsRead rows (1M). Over CompareRowsListed
(10k) differences: counted, not listed (TooMany). text() makes driver values comparable (bytes
hex, times UTC, decoded JSON sorted). studio.CompareRowsWith(id, schema) keeps the other
connection open (openThere). db.Cursor moved from dump. Integration: typed rows on PG + MySQL
compare equal. Mutants all killed but the unique-key read order (equivalent on SQLite).
Step 2 DONE: rowdiff.Match writes the SQL that gives here there's rows: inserts (parents
first, seed.Order; OVERRIDING + CatchUp as the dump), then updates (only the columns that
differ; rows changed alike share one WHERE key IN), then deletes (children first); composite
keys by AND; tables over the listed cap are Skipped with a pointer to Export SQL data.
studio.MatchRowsWith(id, schema, run, expect): same kind of database only, BEGIN/COMMIT when
more than one statement, runs only the SQL shown (409 otherwise), read-only refuses.
GET /api/projects/{id}/compare/rows, GET|POST /api/projects/{id}/match/rows (write deadline
lifted; lists never null). Integration: typed rows on PG + MySQL rewritten by the SQL compare
equal; PG identity insert keeps ids and moves the counter. Mutants all killed.
Step 3 DONE: Compare shows Schema | Rows beside the picker (projects only; snapshots hold no
rows), kept in the address as by=rows. web/src/features/compare/_components/rows-view.tsx:
summary line, one card per table that differs (rows changed alike fold into one line with
their keys; one-sided rows show the row; NULL and empty text read as words), left-out tables
named with the reason, 50 lines then Show more. SQL to match rows: deletes need the tick, runs
only what was shown (409 -> fresh SQL + untick), then rows() is invalidated so it compares
again ("Same rows"). Here/there dots + Mark moved to marks.tsx. Query keys under rows() with
null so data edits compare again. e2e compare.spec.ts covers it. Guidelines review done.
FIX dev-url (fix/dev-url, 2026-12-12): make dev's banner prints Next's http://localhost:3000/ as "running at" (and opens it for a file), with the API on its own "api" line, so nobody edits the UI while looking at the embedded build on :7080.
DOCS readme (docs/readme, 2026-12-12): README rewritten for what shipped since v0.4: query plans, compare by rows, snapshots, migrations, data dump, schema editing, sample, flags incl. -tls-cert/-tls-key, make dev on :3000, full-check before a release.
FIX grid width (docs/readme, 2026-12-12): the Data grid sized its columns to the whole view and then added the 40px row-checkbox column, so every table overflowed and cut its last column; the checkboxes now come out of the same room.
DOCS readme screenshots: Diagram, Data (customers) and Compare by rows retaken from the sample bookshop at 1600x960, dark, on a scratch server.
RESUME HERE (2026-12-12): user is testing on Windows next; after that, fix what they find, then v1.3.0 when they call it (full-check before the tag).
FIX windows console (fix/windows-console, 2026-12-14): cmd.exe printed the banner's color codes as text; ANSI is now switched on at start and the banner goes through lipgloss's writer (plain when piped). Not yet seen on Windows. OPEN from the user's Windows test: installer/Start menu icon, second launch, update from the app.
SECOND LAUNCH (feat/second-launch on top of fix/windows-console, 2026-12-14): starting NexusQL while it runs opens the browser on the running one (with the file given, if any). The port is taken before the banner/browser, so the token never goes to whatever else holds it; GET /running?nonce= proves the token by HMAC over the port (local only, never sends it). Else: a message naming another port. NEXT: comp for Update + Quit in the app, then the Windows installer (Start menu/desktop icon, per user, PATH, no console window); unsigned, so SmartScreen warns once (user saw it, signing later).
UPDATE + QUIT (feat/update-quit on top of feat/second-launch, 2026-12-15; user approved the comp and the daily check on by default): internal/lifecycle.Manager asks GitHub at most daily (retry after 1h offline; ~/.nexusql/updates.json keeps the answer and the switch), installs via selfupdate with progress, then stops the server so main re-executes the new binary (exec on Unix, new process on Windows; NEXUSQL_RESTARTED skips opening the browser). Routes /api/app, /app/update, /app/checks, /app/quit; absent with -expose and in dev. UI: components/app-menu.tsx (top bar), AppItems in project-menu.tsx, app-gate.tsx replaces the page while stopped/restarting; unsaved cell edits ask again. Run for real on Linux: a build stamped 1.1.0 updated itself to v1.2.0 from inside a project and reopened it; Quit exits 0. NOT run on Windows. NEXT: Windows installer, then a Linux app-menu entry in install.sh; macOS later.
STYLE local-notes (feat/update-quit, 2026-12-15): the user's own re-wrap of local-notes.tsx, committed at their request.
WINDOWS INSTALLER (feat/windows-installer on top of feat/update-quit, 2026-12-15): packaging/windows/setup.nsi (NSIS, per user, no admin: %LOCALAPPDATA%\Programs\NexusQL, Start menu, optional desktop icon, PATH, Settings entry) built by build.sh from goreleaser's post-build hook; asset nexusql-setup.exe (no version in the name), listed in checksums.txt; release.yaml installs nsis. cmd/launcher (GUI program, no window) starts nexusql.exe hidden, logs to ~/.nexusql/nexusql.log, shows a message box if it exits with an error in the first 8s, and edits PATH via the registry (NSIS cuts strings at 1024 characters). `nexusql quit` (new) stops the running one; setup uses it. Uninstall asks about saved projects, default keep; `nexusql uninstall` hands over to the setup's uninstaller. In-app updates replace only nexusql.exe. Goreleaser snapshot run passes. CI jobs setup-build/setup-windows run packaging/windows/check.ps1 (install, run, install over, quit, uninstall) on real Windows: NOT RUN YET, nor seen on the user's laptop. Unsigned: README explains SmartScreen. NEXT: Linux app-menu entry in install.sh.
LINUX LAUNCHER (feat/linux-launcher on top of feat/windows-installer, 2026-12-15): hidden `nexusql add-launcher` writes ~/.local/share/applications/nexusql.desktop + a 128px icon (this user, no sudo); install.sh runs it when a desktop is there and not as root (releases before it refuse the word and are skipped quietly). `nexusql uninstall` removes both. Opened from the menu, a port taken by another program shows a desktop notification (NEXUSQL_FROM_MENU). Run with gio launch in a scratch home: starts, second open reuses it, quit, notification. PR #2 (feat/windows-installer): setup-windows passed all 16 checks; the macOS job never got a runner (GitHub capacity). WAITING: user's try of nexusql-setup.exe on their laptop; merge when they say.
STYLE app-menu (feat/linux-launcher, 2026-12-15): the user's editor re-wrapped app-menu.tsx; committed at their request.
MERGED to main 2026-12-15 (user): fix/windows-console, feat/second-launch, feat/update-quit, feat/windows-installer (PR #2), feat/linux-launcher. No tag: the user tests nexusql-setup.exe on Windows first, then calls the release. AT RELEASE: remove the "comes with the release after v1.2.0" note in README's Windows section; make full-check before the tag.
VERSION NUMBER (feat/version-number, 2026-12-16; comp .impeccable/mocks/version.html approved): the version shows beside the name on the home/projects top bar and as the last line of the project menu ("NexusQL 1.3.0 · Up to date" / "· 1.4.0 is out"), also when exposed or in dev. The daily GitHub check no longer holds up GET /api/app (first load waited up to 5s): it runs in the background with a 30s limit, Status says checking, and the page asks again each second until it answers. The user's own app-menu.tsx edit (&apos;) rides this commit at their request.
RELEASE v1.3.0 (2026-12-16, user asked): notes docs/releases/v1.3.0.md; README's 'comes with the release after v1.2.0' note removed; make full-check green on 057ba2a + docs.
