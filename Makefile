.PHONY: build go-build web-build run dev test test-integration e2e export-tools export-check mariadb-check vet web-check check full-check full-go full-web full-e2e clean

UI_DIST := internal/ui/dist

# Full binary with the frontend embedded.
build: web-build
	$(MAKE) go-build

# Go-only build; embeds whatever is in $(UI_DIST) (a build hint page if empty).
go-build:
	go build -o bin/nexusql ./cmd/nexusql

web-build:
	cd web && pnpm install --frozen-lockfile && pnpm run build
	@test -f web/out/index.html || \
		(echo "ERROR: web/out/index.html not found. Frontend build failed." && exit 1)
	find $(UI_DIST) -mindepth 1 ! -name .gitkeep -delete
	cp -r web/out/. $(UI_DIST)/

run: build
	./bin/nexusql

dev:
	@trap 'kill 0' EXIT INT TERM; \
	echo "Starting GO backend on :7080 (air hot-reload)..."; \
	NEXUSQL_ENV=development air & \
	echo "Starting Next.js dev server on :3000..."; \
	cd web && pnpm dev; \
	wait

test:
	go test ./...

# Postgres/MySQL conformance tests in Docker containers (testcontainers-go).
test-integration:
	go test -tags integration ./...

# Browser tests against the built binary (first run: pnpm exec playwright install chromium).
e2e: build
	cd web && pnpm e2e

# Validates the export golden files with the real tools, then recreates the
# TypeORM, GORM and SQLAlchemy exports with their own tools (needs Docker, python3-venv).
export-tools:
	cd tools/exportcheck && pnpm install --frozen-lockfile
	test -x tools/sqlacheck/.venv/bin/python || python3 -m venv tools/sqlacheck/.venv
	tools/sqlacheck/.venv/bin/pip install -q -r tools/sqlacheck/requirements.txt

export-check: export-tools
	cd tools/exportcheck && pnpm check
	go test -tags integration -count=1 -run TestConformance/Export \
		./internal/db/postgres/ ./internal/db/mysql/ ./internal/db/sqlite/ -args -exportcheck

# The MySQL suite, export round trips included, on MariaDB (MARIADB=mariadb:10.11 for another).
MARIADB ?= mariadb:11.4
mariadb-check: export-tools
	NEXUSQL_TEST_MYSQL=$(MARIADB) go test -tags integration -count=1 ./internal/db/mysql/ -args -exportcheck

vet:
	go vet ./...

web-check:
	cd web && pnpm typecheck && pnpm lint && pnpm test && pnpm build

# Everything CI runs.
check: vet test go-build web-check

# Before a merge, push, tag or release. CI runs the MariaDB matrix; e2e and the ORM
# round-trips run alone, since browser tests time out when containers share the CPU.
full-check: build
	$(MAKE) -j --output-sync=target full-go full-web
	$(MAKE) full-e2e
	$(MAKE) export-check

# The integration tag adds files, so this run is the unit tests too.
full-go:
	go vet ./... && go test -tags integration -count=1 ./...

full-web:
	cd web && pnpm typecheck && pnpm lint && pnpm test

full-e2e:
	cd web && pnpm e2e

clean:
	rm -rf web/out web/.next bin
	find $(UI_DIST) -mindepth 1 ! -name .gitkeep -delete
