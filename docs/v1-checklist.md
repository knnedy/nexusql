# Road to v1.0.0

v1.0.0 is a promise: what it does keeps working across 1.x, on the platforms and databases
listed, without losing data or schema. Each 0.x release should tick something off here.
Fixes ship as patch releases (0.5.1), features as minor ones (0.6.0).

## A stable surface

- [ ] **Command line frozen.** `nexusql`, `nexusql <file>`, `nexusql update`, `nexusql uninstall`
      and the flags `-host -port -expose -sqlite-dir -query-timeout -keychain -browser -version`
      keep their meaning in 1.x; a change needs a deprecation first.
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

- [ ] **Write down what is supported** in the README: tested on PostgreSQL 18, MySQL 8.4 and
      SQLite (modernc.org/sqlite 1.64). Older versions people still run (PostgreSQL 14–17,
      MySQL 8.0) and MariaDB are untested: run the conformance suite once on each, then list
      them as supported or not.

## No schema lost without saying so

Exports and Structure either keep a schema feature or say plainly that they leave it out.

- [x] Generated columns, views, materialized views, comments, MySQL `ON UPDATE`, collations,
      index shapes, CHECKs, composite keys in key order (0.4.3–0.5.1).
- [ ] **Triggers** are not read, so every export drops them without a word.
- [ ] **Sequences** other than a column's own (serial, identity) are not read.
- [ ] **Keys into other schemas** are left out of relations; only one schema is shown.
- [ ] **MySQL table-level charset and collation** are not kept (column ones are).
- [x] A MySQL `CALL` shows only its first result set: a known limit (ADR 0010); say so in the
      README.

## Before tagging

- [ ] A security review of `-expose` mode (access token, `-sqlite-dir`), the one way NexusQL is
      reachable from another machine.
- [ ] README: supported databases, known limits, and what 1.x promises.
