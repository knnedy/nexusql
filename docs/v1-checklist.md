# Road to v1.0.0

v1.0.0 is a promise: what it does keeps working across 1.x, on the platforms and databases
listed, without losing data or schema. Each 0.x release should tick something off here.
Fixes ship as patch releases (0.5.1), features as minor ones (0.6.0).

## A stable surface

- [x] **Command line frozen.** `nexusql`, `nexusql <file>`, `nexusql update`, `nexusql uninstall`
      and the flags `-host -port -expose -tls-cert -tls-key -sqlite-dir -query-timeout -keychain
      -browser -version`
      keep their meaning in 1.x; a change needs a deprecation first. Pinned by
      `TestTheCommandLineIsFrozen` (cmd/nexusql): names, defaults and the four usage forms.
- [x] **`~/.nexusql/projects.json` has a format version** (`{"version": 1, "projects": [...]}`).
      0.x files (a bare list) still open; a file from a newer NexusQL is never overwritten.
      NexusQL 0.5.1 and older cannot read the new format: say so in the release notes.
- [x] Passwords live in the system keychain, with `-keychain=false` to keep them in the file
      (0.4.0).
- [x] `nexusql update` verifies checksums and rolls back on failure; checked on every release.

## Platforms checked on real machines

- [x] Linux: each release is downloaded, checksum-verified and updated from the one before.
- [ ] Windows: `go test` passes in CI, but `nexusql uninstall` (deleting the running binary after
      exit) and opening the browser on a file have never run on a real Windows desktop.
- [ ] macOS: `go test` passes in CI, but the binary is unsigned, so Gatekeeper warns on first
      run. Sign and notarise it, or document the one-time step in the README.

## Databases, stated

- [x] **Run the suite on older versions** (2026-12-04, `NEXUSQL_TEST_POSTGRES=postgres:15-alpine`,
      `NEXUSQL_TEST_MYSQL=mysql:8.0` pick the image). PostgreSQL 14, 15, 16, 17 and 18 pass, export
      round trips included (VIRTUAL generated columns exist only from 18). MySQL 8.0 and 8.4 pass.
- [x] **MariaDB 10.11 and 11.4 supported** (0.6.0): the whole MySQL suite, export round trips
      included, runs on both in CI (`make mariadb-check`). Known difference: the SQL console shows
      a MariaDB JSON value as text, as the server sends it; the data grid shows it as JSON.
- [x] **Write down what is supported** in the README (Supported databases).

## No schema lost without saying so

Exports and Structure either keep a schema feature or say plainly that they leave it out.

- [x] Generated columns, views, materialized views, comments, MySQL `ON UPDATE`, collations,
      index shapes, CHECKs, composite keys in key order (0.4.3–0.5.1).
- [x] **Triggers** are read, shown in Structure and recreated by the SQL export; other formats keep
      them as SQL comments (0.7.0). Triggers on views (INSTEAD OF; PostgreSQL, SQLite) are read too.
- [x] **Sequences** (PostgreSQL, MariaDB): standalone ones are read and recreated by the SQL export
      before the tables; a column drawing from one keeps its default instead of becoming `serial`.
      ORM formats list them as SQL comments. MariaDB sequences no longer show up as tables.
- [x] **Keys into other schemas** (and MySQL databases) are read apart from relations, naming
      their schema; the SQL export keeps them as commented `ALTER TABLE`, ORM formats as notes.
      One schema is shown at a time; PostgreSQL switches from the top bar, and Structure lists
      keys into other schemas by their schema.
- [x] **MySQL table-level collation** (which sets the charset) is read and recreated by the SQL
      export; a column taking it now reports it, so every format keeps it per column.
- [x] A MySQL `CALL` that returns several result sets shows each in its own tab in the SQL console
      (each capped at the row limit; a cut set ends the reading).

## Before tagging

- [x] **Security review** (2026-12-04): other sites cannot frame the studio; every request needs
      a token, locally too (kept in `~/.nexusql/token`); `-expose` is HTTPS only, with the user's
      certificate or a kept self-signed one; `-sqlite-dir` resolves links and the console refuses
      ATTACH / VACUUM INTO whenever files are confined.
- [ ] README: what 1.x promises (supported databases and known limits are written).
