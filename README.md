# supaclone

<p align="center">
  <img src="https://img.shields.io/badge/version-0.1.0--alpha-blue?style=flat-square" />
  <img src="https://img.shields.io/badge/postgres-17-336791?style=flat-square&logo=postgresql&logoColor=white" />
  <img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" />
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey?style=flat-square" />
  <img src="https://img.shields.io/badge/open%20source-yes-brightgreen?style=flat-square" />
</p>

<p align="center">
  <strong>A local Supabase migration CLI for copying projects between accounts with transparency, checkpoints, and a polished terminal UI.</strong><br/>
  <em>Working alpha. Built to run locally. No data leaves your machine.</em>
</p>

---

## Current Status

`supaclone` is already runnable as a local CLI tool and a terminal wizard.

- `supaclone --version` works.
- `supaclone --help` works.
- `supaclone migrate` opens the terminal UI.
- The command structure is in place.
- The documentation is split into a user-facing README and a technical migration guide.
- The migration flow is designed around checkpoints and resumability.
- The project is still **alpha**, so some real-world edge cases still need validation.

### What works now
- CLI startup.
- Styled terminal output.
- Interactive migration wizard shell.
- Project structure and command layout.
- Resume/checkpoint design.
- Migration report generation.
- Schema/data migration pipeline design.

### What still needs validation
- Full browser OAuth flow on every Windows setup.
- End-to-end migration on real Supabase projects.
- Storage, Edge Functions, and Auth user migration in production conditions.
- Recovery behavior on partial failures.
- Final polish of the terminal experience across all shells.

---

## Why This Exists

Moving a Supabase project between accounts looks simple at first, but it quickly turns into a multi-step process.

You need to handle:

- PostgreSQL client version matching.
- Session Pooler versus Direct connection.
- Schema dump cleanup.
- Data restore safety.
- Trigger and foreign key behavior.
- Timezone alignment.
- Storage, Auth, and Edge Functions outside of `pg_dump`.
- Clear verification after the migration.

`supaclone` was created to turn that messy process into a repeatable local workflow with visible progress and a clear report at the end.

---

## What It Migrates

### Automatically
| Component | Method | Notes |
|---|---|---|
| Tables | `pg_dump --schema-only` | Structure only. |
| Views | `pg_dump --schema-only` | Regular and materialized views. |
| Indexes | `pg_dump --schema-only` | All definitions. |
| Triggers | `pg_dump --schema-only` | User-defined triggers. |
| Functions and RPCs | `pg_dump --schema-only` | SQL and PL/pgSQL. |
| Foreign keys | `pg_dump --schema-only` | Constraint definitions. |
| Sequences | `pg_dump` + `setval` | Reset after restore. |
| RLS policies | `pg_dump --schema-only` | Row-level security rules. |
| Extensions | `pg_dump --schema-only` | Example: `uuid-ossp`, `pgcrypto`. |
| Table data | `pg_dump --data-only` | All public table rows. |
| Storage buckets | Supabase API | Bucket definitions and metadata. |
| Storage files | Supabase API | Files and paths. |
| Edge Functions | Supabase API | Function code and config. |
| Auth users | Supabase Admin API | Users and metadata, not passwords. |
| Timezone config | SQL | Applied to Supabase roles. |

### Needs manual follow-up
| Component | Why | What the report tells you |
|---|---|---|
| Auth passwords | Supabase does not expose password hashes. | Users must reset passwords. |
| Vault secrets | Encrypted and not readable. | Secret names are listed for recreation. |
| OAuth providers | Project-level settings. | Providers are listed in the report. |
| Custom SMTP | Project-level setting. | Documented after migration. |
| API keys | New project always gets new keys. | Update every client app manually. |

### Out of scope
- Supabase plan transfer.
- Billing transfer.
- Organization-level settings.
- Pro-tier infrastructure features.

---

## How It Works

```text
1. Login       Browser-based Supabase auth.
2. Preflight   Version, connection, disk, and health checks.
3. Dump        Schema and data export from the source project.
4. Sanitize    Remove dump lines that break restore on Supabase.
5. Restore     Restore schema first, then data, then sequences.
6. Assets      Copy storage, functions, and auth-related assets.
7. Post-config Apply timezone and related database settings.
8. Verify      Compare row counts and inspect key objects.
9. Report      Generate a Markdown summary of what happened.
```

Every run writes checkpoint state locally. If the migration stops halfway, you can resume from the last successful step instead of starting over.

---

## Security and Privacy

> Your data stays on your machine.

`supaclone` is a local tool. It communicates only with:

1. Supabase OAuth for authentication.
2. The source Supabase project for reading data.
3. The destination Supabase project for writing data.

It does not use telemetry or a third-party relay server.

Authentication tokens are stored locally with strict file permissions. Database passwords are handled through environment variables and are never embedded in URLs.

If you expose a password by mistake, rotate it immediately in the Supabase dashboard.

---

## Installation

### Go install
```bash
go install github.com/YOUR_USERNAME/supaclone@latest
```

### Build from source
```bash
git clone https://github.com/YOUR_USERNAME/supaclone.git
cd supaclone
go build -o supaclone .
```

### Windows
```powershell
.\supaclone.exe --version
```

---

## How to Run

### 1. Authenticate
```bash
supaclone login
```

This opens the browser for Supabase authentication. If the browser does not open automatically, open the shown URL manually.

### 2. Start the migration wizard
```bash
supaclone migrate
```

This opens the interactive terminal UI. Press Enter to begin and follow the steps shown on screen.

### 3. Resume if needed
```bash
supaclone resume
```

Use this if a step fails and you want to continue from the last saved checkpoint.

---

## Quick Start

```bash
supaclone login
supaclone migrate
```

That is the fastest path.

The wizard will guide you through:
1. Source selection.
2. Destination selection.
3. Preflight checks.
4. Migration steps.
5. Verification.
6. Final report.

---

## Command Reference

### `supaclone login`
Authenticate with Supabase through the browser.

```bash
supaclone login
```

### `supaclone accounts`
List saved authenticated accounts.

```bash
supaclone accounts
```

### `supaclone logout`
Remove a saved account.

```bash
supaclone logout --account source
```

### `supaclone preflight`
Run checks before starting migration.

```bash
supaclone preflight --source <project-ref> --dest <project-ref>
```

### `supaclone dump`
Export schema or data from the source project.

```bash
supaclone dump --schema-only
supaclone dump --data-only
```

### `supaclone sanitize`
Clean a schema dump so it can restore correctly on Supabase.

```bash
supaclone sanitize --input schema.sql --output schema_clean.sql
```

### `supaclone restore`
Restore a dump into the destination project.

```bash
supaclone restore --input schema_clean.sql
```

### `supaclone migrate`
Run the full interactive migration wizard.

```bash
supaclone migrate
```

### `supaclone resume`
Continue from the last saved checkpoint.

```bash
supaclone resume
```

### `supaclone verify`
Compare source and destination after migration.

```bash
supaclone verify --source <project-ref> --dest <project-ref>
```

### `supaclone report`
Generate or print the migration report.

```bash
supaclone report
```

### `supaclone postconfig`
Apply timezone and post-migration database settings.

```bash
supaclone postconfig --timezone Africa/Algiers
```

---

## Example Output

```text
supaclone v0.1.0-alpha

Copy any Supabase project to a new account.
Schema. Data. Storage. Functions. Auth.

Press Enter to begin...
```

```text
[1/9] Preflight checks
✅ pg_dump version detected
✅ Source project reachable
✅ Destination project reachable
✅ Enough disk space available
```

```text
Migration complete.

Report saved to:
migration-report-2026-05-23.md
```

---

## What You Should Test

Before using this on a real project, test the following:

- `supaclone --version`
- `supaclone --help`
- `supaclone login`
- `supaclone migrate`
- `supaclone preflight`
- `supaclone verify`
- A test migration between two free-tier Supabase projects
- Passwords with special characters
- Windows Terminal rendering
- Resume after an interrupted run

---

## Known Limitations

This is a working alpha.

That means:

- OAuth may need dashboard redirect configuration.
- Some migration features still need real-world validation.
- Not every Supabase edge case is covered yet.
- The UI is good, but still evolving.
- The tool should be tested on non-production projects first.

---

## Roadmap

### Next
- Better OAuth flow stability.
- Full real-project validation.
- More complete asset migration.
- Better retry handling.
- More polished TUI feedback.

### Later
- Better packaging.
- Binary release automation.
- Windows installer.
- Optional support for plain PostgreSQL workflows.

---

## Contributing

Contributions are welcome, especially if you find:

- A new `pg_dump` edge case.
- A restore failure pattern.
- A Supabase API change.
- A better sanitize rule.
- A report improvement.

If you change sanitization behavior, update the technical guide as well.

---

## License

MIT.

---

## Credits

Built on top of a practical migration workflow documented in the technical guide.  
The long-form guide in `docs/migration-guide.md` explains every step in detail.

---

<p align="center">
  <sub>Made for people who want a clear, local, and trustworthy way to copy Supabase projects.</sub>
</p>