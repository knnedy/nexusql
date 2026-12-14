# NexusQL

[![Latest release](https://img.shields.io/github/v/release/knnedy/nexusql?label=release)](https://github.com/knnedy/nexusql/releases/latest)
[![CI](https://github.com/knnedy/nexusql/actions/workflows/ci.yaml/badge.svg)](https://github.com/knnedy/nexusql/actions/workflows/ci.yaml)

A local-first SQL data studio. See how your tables relate, browse and edit rows, change the schema, run SQL and see how it runs, seed fake data, compare two databases (schema and rows) and export to SQL or your ORM. Supports Postgres, MySQL, MariaDB and SQLite. One binary, nothing else to install: it runs on your machine and talks only to your databases, apart from asking GitHub once a day whether a new version is out (you can turn that off).

![The Diagram view of a bookshop database, with the books table selected and its details open](docs/assets/preview-canvas.png)
_Diagram: tables grouped around the ones they link to, with the selected table's relationships, columns and checks._

![The Data view of the customers table](docs/assets/preview-explorer.png)
_Data: sort, search, filter, edit, add and delete rows, and follow a key to the row it points at._

![Compare by rows: the bookshop against a staging copy, table by table](docs/assets/preview-compare.png)
_Compare: another project's rows beside this one's, changed values marked, and the SQL that makes them match._

---

## Features

- **Single binary**: no separate services. One file, run it anywhere.
- **Diagram**: every table and key, grouped around the tables they link to, with a details card for the selected table and PNG export.
- **Data**: a grid with sorting, search, typed filters and paging done by the database. Edit cells inline (changes wait until you save them), add and delete rows, follow a key to the row it points at, import and export CSV. Works from the keyboard.
- **Structure**: each table's columns, keys, indexes, checks, triggers and delete rules, plus its `CREATE` statement; views, materialized views, enums and sequences too. Create tables, add, rename, change and delete columns and indexes, from a form that shows the SQL before it runs.
- **SQL console**: a dock under every view, with history, saved queries kept per project, a confirmation step before anything that writes, and JSON/CSV copies of results.
- **Query plans**: Explain shows how the database runs a statement as one tree of steps, which step costs most, and the one fix worth making (an index, fresher statistics), written into the console for you to run. Postgres and MySQL can also run it and measure.
- **Compare**: another saved project beside this one, by schema or by rows, with the SQL that makes this one match it. Snapshots save a schema to compare with later and go back to. The schema SQL also downloads as a migration for goose, dbmate or golang-migrate.
- **Seed data**: fills tables with realistic fake rows in key order, keeping to foreign keys, enums and CHECK constraints, with a preview before anything is written.
- **Export**: the schema as SQL DDL, Prisma, Drizzle, Kysely, TypeORM, Sequelize, GORM, SQLAlchemy, DBML or Mermaid ER; the rows as SQL `INSERT`s. For the whole schema or a table and its neighbours.
- **Sample database**: no database to hand? Explore a made-up bookshop from the start page.
- **Row counts**: each table's size in the sidebar, exact for small tables and estimated for large ones.
- **Search**: Ctrl+K finds any table, column, saved query or action.
- **Read-only mode**: one switch, enforced by the database, keeps a connection from writing.
- **Secure by default**: local only, with an access token on every request; `-expose` serves HTTPS.
- **Dark and light theme.**

---

## Installation

### Download the binary

```bash
curl -fsSL https://raw.githubusercontent.com/knnedy/nexusql/main/install.sh | sh
```

Then run:

```bash
nexusql
```

It opens your browser on `http://127.0.0.1:7080/`. On a Linux desktop, the script also adds NexusQL to your apps menu; opened from there it needs no terminal, and **Quit NexusQL** in its menu stops it.

The script is for Linux and macOS.

#### Windows

Download [nexusql-setup.exe](https://github.com/knnedy/nexusql/releases/latest/download/nexusql-setup.exe) and open it. (It comes with the release after v1.2.0; until then, use the zip below.) It puts NexusQL in the Start menu and, if you like, on the desktop, and adds the `nexusql` command to new terminals. It installs for your account only, so it needs no administrator, and it uninstalls from Windows Settings like any other app. There is no window to keep open: stop NexusQL with **Quit NexusQL** in its menu.

The installer is not signed yet, so Windows may say it "protected your PC": choose **More info**, then **Run anyway**. To check the file first, compare its SHA-256 with `checksums.txt` in the [release](https://github.com/knnedy/nexusql/releases/latest).

Prefer no installer? Unzip `nexusql_<version>_windows_amd64.zip` from the same release and run `nexusql.exe`.

### Updating

```bash
nexusql update        # sudo nexusql update if it lives in /usr/local/bin
```

Or update from the app: **Running on …** in the top bar (the project menu, once a database is open) shows when a new version is out, installs it and restarts, and has **Quit NexusQL**. Where NexusQL lives in a folder that needs an administrator, it gives you the command instead. The daily check sends nothing about you or your databases; switch it off in the same menu. With `-expose`, the page offers none of this.

Either way, NexusQL downloads the latest release, checks it against the release's checksums and replaces the binary. NexusQL 0.4.0 and older have no `update` command: run the install script again instead.

---

## Usage

```
Usage: nexusql [flags]   start the studio
       nexusql ./app.db  start it on a SQLite file (flags may follow the file)
       nexusql quit      stop the one that is running
       nexusql update    replace this binary with the latest release
       nexusql uninstall remove NexusQL, and your saved projects if you say so

Flags:
  -browser
    	open the browser when NexusQL starts (with -expose, only on a file given to open) (default true)
  -expose
    	allow a non-loopback -host; served over HTTPS with a new access token each run
  -host string
    	network interface to bind (default 127.0.0.1)
  -keychain
    	keep saved passwords in the OS keychain; false keeps them in projects.json (default true)
  -port string
    	TCP port for the web server (default 7080)
  -query-timeout duration
    	longest a single database statement may run (default 30s)
  -sqlite-dir string
    	only open SQLite files in this directory (needed for SQLite when exposed)
  -tls-cert string
    	HTTPS certificate file (PEM); with -expose and no certificate, NexusQL makes one
  -tls-key string
    	private key file (PEM) for -tls-cert
  -version
    	print version and exit
```

### Examples

```bash
# run with defaults
nexusql

# open a SQLite file: saves it as a project and opens the browser on it
nexusql ./app.db

# run on a custom port
nexusql -port 9090

# reach it from another machine over HTTPS (prints a URL with an access token, new each run)
nexusql -host 0.0.0.0 -expose

# the same with your own certificate
nexusql -host 0.0.0.0 -expose -tls-cert cert.pem -tls-key key.pem

# check version
nexusql -version
```

NexusQL listens on `127.0.0.1` only, and every request needs an access token, so other accounts on the same computer can't use your saved connections. You never handle it: `nexusql` opens your browser with the token, the browser keeps it, and bookmarks keep working across restarts (pass `-browser=false` to open it yourself with the printed link). For another browser, add the token kept in `~/.nexusql/token` to the address as `?token=`. Binding any other interface requires `-expose`, which makes a new token on every run and serves HTTPS only, so the token and your data never cross the network in the clear. Without a certificate, NexusQL makes one and keeps it in `~/.nexusql/tls`: each browser asks you once to accept it; check that the SHA-256 fingerprint it shows matches the one `nexusql` prints. To use your own certificate, pass `-tls-cert cert.pem -tls-key key.pem`. Anyone holding a token URL gets full access to the connected database.

On first launch, connect to a database with a connection URI (`postgres://`, `mysql://` or `sqlite://`; MariaDB uses `mysql://`), or explore the sample bookshop. NexusQL reads the schema and opens the Diagram. Connections you have used are listed under Projects.

MySQL URIs accept the options `tls` (`true`, `skip-verify`, `preferred`), `charset`, `collation`, `timeout`, `readTimeout` and `writeTimeout`, e.g. `mysql://user:pass@host:3306/app?tls=true`. Other options are refused. Percent-encode special characters in the password.

### Supported databases

The full test suite, exports recreated by their own tools included, runs on every change against the versions in bold; the others passed it for 0.6.0.

| Database   | Versions                         |
| ---------- | -------------------------------- |
| PostgreSQL | 14, 15, 16, 17, **18**           |
| MySQL      | 8.0, **8.4**                     |
| MariaDB    | **10.11**, **11.4**              |
| SQLite     | **any file SQLite 3 can open**   |

Known limits:

- **One schema at a time:** switch the PostgreSQL schema, or the MySQL/MariaDB database, from the top bar; the list holds those you can see that have tables. Foreign keys into other schemas (or MySQL databases) are listed in Structure and kept as commented `ALTER TABLE` in the SQL export, as notes in ORM formats.
- **Sequences** (PostgreSQL, MariaDB) are recreated by the SQL export, before the tables that draw from them; ORM formats list them as SQL comments.
- **A MySQL table's own collation** is recreated by the SQL export; ORM formats keep each column's collation but not the table default, which only matters for columns added later.
- Where an export format has no way to say something (an index shape, a CHECK, a view, a trigger), the export keeps it as a comment, usually with the SQL to add it.
- In the SQL console, a MariaDB JSON value shows as text; the data grid shows it as JSON.

---

## Studio

One workspace per database: the tables down the left, five views across the top, and the SQL console docked underneath. The view and the selected table live in the URL, so a reload or the Back button comes back to the same place.

| View          | Contents                                                                                                                       |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| **Diagram**   | Tables grouped by what they link to · details card · auto-layout · PNG export                                                  |
| **Data**      | Rows with sort, search, filters and paging · inline editing · adding and deleting rows · key-following · CSV import and export |
| **Structure** | Every table at a glance, then one table's columns, keys, checks, delete rules and `CREATE` SQL · edit tables, columns, indexes    |
| **Compare**   | Another saved project by schema or by rows, and the SQL that makes this one match it · schema snapshots to see what changed since and go back to · schema changes as a migration for goose, dbmate or golang-migrate |
| **Export**    | DDL, rows as SQL, Prisma, Drizzle, Kysely, TypeORM, Sequelize, GORM, SQLAlchemy, DBML, Mermaid and diagram images                                      |

| Shortcut | Does                     |
| -------- | ------------------------ |
| Ctrl+K   | Search tables, columns, saved queries and actions |
| Ctrl+J   | Open or close the SQL console |
| Ctrl+B   | Show or hide the tables sidebar |
| /        | Filter the tables sidebar |
| Ctrl+Enter | Run the SQL in the console |
| Ctrl+Shift+Enter | Explain the SQL in the console: how the database runs it |
| Ctrl+S   | Save the console's SQL as a saved query |
| ?        | List the shortcuts |

---

## Manual Installation

If you prefer to install manually:

Each [release](https://github.com/knnedy/nexusql/releases/latest) has an archive per platform, named `nexusql_<version>_<os>_<arch>`: `linux` or `darwin` (macOS) with `amd64` or `arm64` as `.tar.gz`, and `windows_amd64` as `.zip`. `nexusql-setup.exe` is the Windows installer.

```bash
VERSION=1.2.0   # or the latest, shown at the top of this page
curl -LO https://github.com/knnedy/nexusql/releases/download/v$VERSION/nexusql_${VERSION}_linux_amd64.tar.gz
tar -xzf nexusql_${VERSION}_linux_amd64.tar.gz nexusql
sudo mv nexusql /usr/local/bin/
```

---

## Building from Source

**Requirements**

- Go 1.26+
- Node.js 20.9+
- pnpm

```bash
git clone https://github.com/knnedy/nexusql.git
cd nexusql
make build
./bin/nexusql
```

`make build` builds the frontend as a static export, embeds it into `internal/ui/dist`, then compiles the Go binary to `bin/nexusql`.

For development with hot reload:

```bash
make dev
```

It starts the Go API under `air` on `:7080` and the Next.js dev server on `:3000`. Open `http://localhost:3000`, as the banner says: `:7080` serves the last embedded build, not your edits.

Other targets:

```bash
make run       # build then run ./bin/nexusql
make go-build  # Go only; embeds whatever is in internal/ui/dist
make test      # go test ./...
make test-integration  # Postgres/MySQL tests in Docker
make mariadb-check     # the MySQL tests on MariaDB (MARIADB=mariadb:10.11 for another)
make e2e       # browser tests against the built binary (Playwright)
make export-check  # validate export golden files with the real Prisma/Drizzle/Kysely/TypeORM/GORM/SQLAlchemy/DBML/Mermaid tools
make check     # vet, unit tests, Go build, web typecheck/lint/test/build
make full-check  # everything: build, Go integration, web, e2e, export-check (before a release)
make clean     # remove build artifacts (web/out, web/.next, bin, internal/ui/dist)
```

Building and running NexusQL needs only Go, Node and pnpm. The checks behind some targets need more on the development machine; none of it ships in the binary:

| Target | Also needs |
| --- | --- |
| `make test-integration` | Docker (Postgres and MySQL run in containers) |
| `make mariadb-check` | Docker, and what `make export-check` needs |
| `make e2e` | Playwright's Chromium (`pnpm exec playwright install chromium` in `web/`) |
| `make export-check` | Docker; a C compiler for cgo (GORM's SQLite driver); Python 3 with `venv` (on Debian/Ubuntu: `sudo apt install python3-venv`). Its Node, Go and Python tools install into `tools/` on first run. |

See [CONTRIBUTING.md](CONTRIBUTING.md#project-structure) for the project layout.

---

## Verifying Downloads

```bash
curl -LO https://github.com/knnedy/nexusql/releases/download/v$VERSION/checksums.txt
sha256sum -c --ignore-missing checksums.txt
```

The install script, `nexusql update` and **Update and restart** in the app do this check for you.

---

Saved projects live in `~/.nexusql/projects.json`. Their passwords go to the OS keychain (macOS Keychain, Windows Credential Manager, or GNOME Keyring/KWallet on Linux) under "NexusQL"; where no keychain answers, they stay in that file, readable only by you.

## Uninstalling

```bash
nexusql uninstall
```

It asks whether to delete your saved projects too; if you say yes, it removes their passwords from the keychain and then `~/.nexusql`. Run it without `sudo`, so it reaches your own projects; if the binary needs administrator rights to delete, it prints the one command to finish with.

By hand: delete the binary and `~/.nexusql`, and the entries named "NexusQL" in your keychain.

---

## Tech Stack

| Layer        | Technology                                                                                               |
| ------------ | -------------------------------------------------------------------------------------------------------- |
| Backend      | Go, `chi/v5`, `pgx/v5`, one provider interface for Postgres, MySQL (and MariaDB) and SQLite               |
| Frontend     | Next.js (static export), TypeScript, Tailwind CSS v4, Base UI, TanStack Query, TanStack Table, React Flow (`@xyflow/react`), Zustand |
| Fake data    | [GoFakeIt](https://github.com/brianvoe/gofakeit)                                                         |
| Distribution | Single binary via `go:embed`                                                                             |

---

## License

MIT © 2026 [knnedy](https://github.com/knnedy) — see [LICENSE](LICENSE) for details.
