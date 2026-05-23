<p align="center">
  <img src="https://img.shields.io/badge/version-0.1.0--alpha-blue?style=flat-square" />
  <img src="https://img.shields.io/badge/postgres-17-336791?style=flat-square&logo=postgresql&logoColor=white" />
  <img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" />
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey?style=flat-square" />
  <img src="https://img.shields.io/badge/open%20source-yes-brightgreen?style=flat-square" />
</p>

<h1 align="center">supaclone</h1>

<p align="center">
  <strong>Copy any Supabase project to a new account — schema, data, storage, functions, and everything in between.</strong><br/>
  <em>One command. Full transparency. No data leaves your machine.</em>
</p>

---

## Why This Exists

Moving a Supabase project between accounts sounds like it should be a 5-minute task.  
It isn't.

You quickly discover that:

- The **Direct connection** requires IPv6, which most networks don't support
- `pg_dump` silently fails if its version doesn't match the server's PostgreSQL version
- The schema dump contains lines that **break on a fresh Supabase project** (`CREATE SCHEMA public`, `\restrict`, ownership commands)
- Restoring data fails with a cryptic permission error because `ALTER TABLE ... DISABLE TRIGGER ALL` requires superuser
- After a successful restore, your sequences are out of sync, your timezone is wrong, and your API keys need updating everywhere
- Auth users, Storage buckets, Edge Functions, and Vault secrets are **not covered by `pg_dump`** at all — and nobody tells you that upfront

`supaclone` was built by someone who went through all of this manually, documented every edge case, and turned the entire process into a reliable, resumable, transparent CLI tool.

This is that tool.

---

## What It Does (And What It Doesn't)

### ✅ Migrated automatically

| Component | Method | Notes |
|-----------|--------|-------|
| Tables (schema) | `pg_dump --schema-only` | All tables, types, domains |
| Views | `pg_dump --schema-only` | Standard + materialized views |
| Indexes | `pg_dump --schema-only` | All index definitions |
| Triggers | `pg_dump --schema-only` | User-defined triggers |
| Functions & RPCs | `pg_dump --schema-only` | PL/pgSQL + SQL functions |
| Foreign keys | `pg_dump --schema-only` | All constraints |
| Sequences | `pg_dump` + `setval` | Auto-synced to max IDs after restore |
| RLS policies | `pg_dump --schema-only` | All row-level security rules |
| Extensions | `pg_dump --schema-only` | e.g. `uuid-ossp`, `pgcrypto` |
| Table data | `pg_dump --data-only` | All rows, all public tables |
| Storage buckets | Supabase Management API | Bucket definitions + metadata |
| Storage files | Supabase Storage API | All objects, preserving paths |
| Edge Functions | Supabase Management API | Source code + config |
| Auth users | Supabase Admin API | Emails, metadata (not passwords) |
| Database webhooks | Supabase Management API | All webhook definitions |
| Timezone config | SQL `ALTER ROLE` | Applied to all Supabase roles |

### ⚠️ Requires manual follow-up (tool reports these explicitly)

| Component | Why | What the tool tells you |
|-----------|-----|------------------------|
| Auth passwords | Supabase does not expose hashed passwords via API | Users must reset passwords on first login |
| Vault secrets | Encrypted — cannot be read via API | Tool lists all secret names so you can recreate them |
| Realtime channel config | No public migration API | Tool exports config as JSON for manual import |
| OAuth providers | Stored at project level, not exportable | Tool prints your current provider list |
| Custom SMTP config | Project-level setting | Documented in the post-migration report |
| API keys | New project = new keys | Report lists every place you need to update |

### ❌ Out of scope (documented clearly, never silently skipped)

- Supabase Pro-tier features (PITR, read replicas, custom domains)
- Billing plan transfer
- Organization-level settings

---

## How It Works

```
┌─────────────────────────────────────────────────────────────┐
│                        supaclone                          │
│                                                             │
│  1. Login        OAuth via browser — no passwords typed     │
│  2. Preflight    Version checks, connectivity, disk space   │
│  3. Dump         pg_dump schema + data from source          │
│  4. Sanitize     Remove lines that break Supabase restore   │
│  5. Restore      psql schema → data → sequences             │
│  6. Assets       Storage + Edge Functions + Auth via API    │
│  7. Post-config  Timezone, sequences, extension checks      │
│  8. Verify       Row counts, view list, spot checks         │
│  9. Report       Full Markdown report: what worked, what    │
│                  needs manual follow-up, nothing hidden     │
└─────────────────────────────────────────────────────────────┘
```

Every step writes its status to a **checkpoint file** (`.supaclone-state.json`).  
If step 5 fails, you fix the issue and run `supaclone resume` — it picks up from step 5.  
You never re-run steps that already succeeded.

---

## Security & Privacy

> **Your data never leaves your machine.**

`supaclone` is a local CLI tool. It runs entirely on your computer and communicates only with:

1. **Supabase OAuth** — to authenticate your accounts (same as `supabase login`)
2. **Your source Supabase project** — to read schema and data
3. **Your destination Supabase project** — to write schema and data

No telemetry. No analytics. No third-party servers. No cloud relay.

Because this project is **fully open source**, you can read every line of code and verify this yourself before running a single command. This is intentional: tools that handle your production database credentials must be auditable.

### Authentication flow

```
$ supaclone login

→ Opening browser: https://supabase.com/dashboard/sign-in
→ Waiting for OAuth callback on localhost:7777 ...
✅ Authenticated as mounir@example.com
   Token saved to ~/.config/supaclone/credentials.json (mode 0600)
```

The OAuth token is stored locally with strict file permissions (`0600`).  
It is used only to call the Supabase Management API on your behalf.  
**You never type your Supabase account password into the terminal.**

### Database credentials

Database passwords are handled exclusively via the `PGPASSWORD` environment variable — never embedded in URLs or logged to stdout. If a password contains special characters (`@`, `#`, `%`, `!`), the tool handles escaping correctly and warns you if it detects a potentially problematic password.

---

## Installation

### One-line install (recommended)

**macOS / Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/YOUR_USERNAME/supaclone/main/install.sh | sh
```

**Windows (PowerShell):**
```powershell
iwr https://raw.githubusercontent.com/YOUR_USERNAME/supaclone/main/install.ps1 | iex
```

### Go install
```bash
go install github.com/YOUR_USERNAME/supaclone@latest
```

### npm / npx (no install needed)
```bash
npx supaclone@latest migrate
```

### Download binary
Pre-built binaries for every release are available on the [Releases page](https://github.com/YOUR_USERNAME/supaclone/releases):

| Platform | File |
|----------|------|
| macOS (Apple Silicon) | `supaclone_darwin_arm64.tar.gz` |
| macOS (Intel) | `supaclone_darwin_amd64.tar.gz` |
| Linux (x86_64) | `supaclone_linux_amd64.tar.gz` |
| Windows (x86_64) | `supaclone_windows_amd64.zip` |

### Verify installation
```bash
supaclone --version
# supaclone v0.1.0 (postgres client: 17.x)
```

---

## Quick Start

```bash
# Step 1: Authenticate with your Supabase accounts
supaclone login

# Step 2: Run the interactive migration wizard
supaclone migrate

# That's it. The wizard guides you through everything.
```

The interactive wizard will:
1. Let you select source and destination projects from your authenticated accounts
2. Run preflight checks and show you exactly what will be migrated
3. Ask for confirmation before touching anything
4. Run each step with live progress output
5. Generate a full migration report when done

---

## CLI Reference

### `supaclone login`
Authenticate with one or more Supabase accounts via browser OAuth.

```bash
supaclone login
supaclone login --account source    # Label this account "source"
supaclone login --account dest      # Label this account "dest"
supaclone accounts                  # List authenticated accounts
supaclone logout --account source   # Remove saved credentials
```

### `supaclone migrate`
Run the full interactive migration wizard.

```bash
supaclone migrate                          # Interactive wizard
supaclone migrate --source <project-ref>  \
                    --dest   <project-ref>  \
                    --yes                    # Non-interactive (CI/CD)
supaclone migrate --dry-run               # Simulate without writing
supaclone migrate --schema-only           # Skip data migration
supaclone migrate --skip storage          # Skip a specific component
```

### `supaclone preflight`
Run pre-migration checks only (no changes made).

```bash
supaclone preflight --source <project-ref> --dest <project-ref>
```

**Checks performed:**
- `pg_dump` / `psql` installed and version matches Supabase server
- Source project is active (not paused)
- Destination project is healthy
- Source and destination connections reachable via Session Pooler
- Sufficient disk space for dumps
- Source and destination are different projects

### `supaclone resume`
Resume a migration that was interrupted.

```bash
supaclone resume                     # Resume from last checkpoint
supaclone resume --step restore      # Re-run a specific step
supaclone resume --step assets       # Re-run assets step only
```

**Available steps:** `dump`, `sanitize`, `restore`, `assets`, `post-config`, `verify`

### `supaclone verify`
Run post-migration verification against an already-migrated destination.

```bash
supaclone verify --source <ref> --dest <ref>
```

**Checks performed:**
- Row counts match for every table
- All views exist and are queryable
- All functions present
- Sequences in sync with data
- Spot-check sample rows from critical tables

### `supaclone report`
Print the migration report from the last run.

```bash
supaclone report                    # Print to terminal
supaclone report --output report.md # Save as Markdown file
```

---

## What the Output Looks Like

```
supaclone v0.1.0

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Source       acme-gym-prod  (aws-eu-west-1)
  Destination  acme-gym-v2    (aws-eu-west-1)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

[1/9] Preflight checks
  ✅ pg_dump 17.4 matches server PostgreSQL 17.4
  ✅ Source project: ACTIVE_HEALTHY
  ✅ Destination project: ACTIVE_HEALTHY
  ✅ Source connection OK (Session Pooler)
  ✅ Destination connection OK (Session Pooler)
  ✅ Disk space: 1.2 GB available, ~45 MB needed
  ✅ Projects are different

[2/9] Dumping schema
  ✅ schema.sql — 847 lines (23 tables, 12 views, 38 functions, 5 triggers)

[3/9] Sanitizing schema dump
  ✅ Removed: CREATE SCHEMA public
  ✅ Removed: COMMENT ON SCHEMA public
  ✅ Removed: \restrict / \unrestrict
  ✅ Removed: 3 ownership commands
  ✅ schema_clean.sql ready

[4/9] Dumping data
  ✅ data.sql — 14,203 rows across 23 tables (2.1 MB)

[5/9] Restoring schema → destination
  ✅ 23 tables created
  ✅ 12 views created
  ✅ 38 functions created
  ✅ 5 triggers created
  ✅ 41 indexes created
  ✅ 28 foreign keys created
  ✅ RLS policies applied

[6/9] Restoring data → destination
  ✅ 14,203 rows inserted (single transaction)
  ✅ 23 sequences reset to max IDs

[7/9] Migrating assets
  ✅ Storage: 3 buckets, 142 files (18.4 MB)
  ✅ Edge Functions: 4 functions deployed
  ⚠️  Auth users: 37 accounts copied (passwords cannot be migrated — users must reset)

[8/9] Post-configuration
  ✅ Timezone set to Africa/Algiers on all roles
  ✅ Extensions verified: uuid-ossp, pgcrypto, pg_trgm

[9/9] Verification
  ✅ Row counts match: 23/23 tables
  ✅ Views queryable: 12/12
  ✅ Functions present: 38/38
  ✅ Sequences in sync
  ✅ Spot checks passed

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Migration complete in 3m 42s
  Report saved → migration-report-2026-05-23.md
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

---

## Migration Report

After every run, `supaclone` generates a detailed Markdown report:

```markdown
# Migration Report — 2026-05-23 01:42 UTC

## Summary
- Source: acme-gym-prod → Destination: acme-gym-v2
- Duration: 3m 42s
- Status: ✅ Complete with 1 manual action required

## What Was Migrated
| Component      | Status | Details                          |
|----------------|--------|----------------------------------|
| Schema         | ✅     | 23 tables, 12 views, 38 functions |
| Data           | ✅     | 14,203 rows                      |
| Storage        | ✅     | 3 buckets, 142 files             |
| Edge Functions | ✅     | 4 functions                      |
| Auth users     | ⚠️     | 37 accounts — passwords reset needed |
| RLS policies   | ✅     | All policies applied             |
| Triggers       | ✅     | 5 triggers active                |

## Manual Actions Required
1. **Auth passwords** — 37 users must use "Forgot Password" to set a new password.
   → Send them to: https://NEW_PROJECT_ID.supabase.co/auth/v1/recover

2. **API keys** — Update these in your client apps:
   - New project URL: https://xyzabcdef.supabase.co
   - New anon key: [see Project Settings → API Keys]
   - New service_role key: [see Project Settings → API Keys]

3. **Vault secrets** — 2 secrets detected (names: stripe_key, smtp_password).
   Recreate them at: Dashboard → Vault

## Row Count Verification
| Table              | Source | Destination | Match |
|--------------------|--------|-------------|-------|
| products           | 847    | 847         | ✅    |
| orders             | 3,201  | 3,201       | ✅    |
| customers          | 1,204  | 1,204       | ✅    |
| ...                | ...    | ...         | ✅    |
```

---

## Architecture

```
supaclone/
├── cmd/
│   ├── root.go          # CLI entry point (Cobra)
│   ├── login.go         # OAuth browser flow
│   ├── migrate.go       # Interactive wizard
│   ├── preflight.go     # Pre-flight checks
│   ├── resume.go        # Resume from checkpoint
│   ├── verify.go        # Post-migration verification
│   └── report.go        # Report generation
│
├── internal/
│   ├── auth/
│   │   ├── oauth.go     # Browser OAuth + local callback server
│   │   └── store.go     # Credential storage (mode 0600)
│   │
│   ├── supabase/
│   │   ├── client.go    # Management API client
│   │   ├── projects.go  # List/select projects
│   │   └── version.go   # Detect PostgreSQL server version
│   │
│   ├── pg/
│   │   ├── connect.go   # Test connections (Session Pooler)
│   │   ├── dump.go      # pg_dump wrapper
│   │   └── restore.go   # psql wrapper
│   │
│   ├── sanitize/
│   │   ├── schema.go    # Apply sanitize patterns
│   │   └── patterns.go  # Load patterns from config (NEVER hardcoded)
│   │
│   ├── assets/
│   │   ├── storage.go   # Migrate Storage buckets + files
│   │   ├── functions.go # Migrate Edge Functions
│   │   └── auth.go      # Migrate Auth users via Admin API
│   │
│   ├── verify/
│   │   └── checks.go    # Row counts, views, sequences
│   │
│   ├── checkpoint/
│   │   └── state.go     # Read/write .supaclone-state.json
│   │
│   └── report/
│       └── generate.go  # Markdown report builder
│
├── config/
│   └── sanitize-patterns.yaml   # Lines to remove from schema dump
│                                # Updated here when Supabase changes behavior
│                                # NO code changes needed
├── ui/
│   └── tui.go           # Terminal UI (charmbracelet/lipgloss)
│
└── docs/
    ├── README.md
    ├── troubleshooting.md
    └── what-is-not-migrated.md
```

### Key Design Decision: Sanitize Patterns in Config

One of the most important architectural choices is that **schema dump sanitization rules live in `config/sanitize-patterns.yaml`**, not hardcoded in Go source code.

When Supabase upgrades PostgreSQL and `pg_dump` starts emitting new syntax that breaks on restore, the fix is a one-line addition to that YAML file — no recompilation, no new release required for simple fixes.

```yaml
# config/sanitize-patterns.yaml
remove_lines:
  - pattern: "^CREATE SCHEMA public;"
    reason: "public schema already exists on every Supabase project"
  - pattern: "^COMMENT ON SCHEMA public"
    reason: "requires permissions not available to postgres role"
  - pattern: "^\\\\restrict"
    reason: "pg_dump 17 psql meta-command, causes errors on restore"
  - pattern: "^\\\\unrestrict"
    reason: "pg_dump 17 psql meta-command, causes errors on restore"
```

---

## How Breaking Changes Are Handled

Supabase evolves quickly. Here is how `supaclone` is designed to stay resilient:

| Risk | How supaclone handles it |
|------|---------------------------|
| PostgreSQL version upgrade | Preflight detects version mismatch before dump, shows fix instructions |
| New pg_dump syntax that breaks restore | Add one line to `sanitize-patterns.yaml` — no code change |
| Pooler connection string format change | Connection layer is abstracted; update one config, not every command |
| Permission changes (what `postgres` role can do) | Tool never relies on superuser. Uses `session_replication_role = replica` for trigger bypass |
| Special characters in passwords | Always uses `PGPASSWORD` env var, never URL-embedded, escape-safe |
| New Supabase Management API version | API client versioned separately from core migration logic |

---

## Troubleshooting

A full troubleshooting guide is available at [`docs/troubleshooting.md`](docs/troubleshooting.md).

The most common issues and their solutions:

| Error | Cause | Fix |
|-------|-------|-----|
| `server version mismatch` | pg_dump older than server | `supaclone preflight` shows exact install command |
| `ENOTFOUND tenant/user not found` | Destination still initializing | Wait 2-3 min, run `supaclone resume` |
| `permission denied: system trigger` | Missing session_replication_role | Update to latest supaclone (fixed in v0.1.1+) |
| `password authentication failed` | Wrong password or special characters | Use `supaclone login` to re-authenticate |
| `relation does not exist` | Function uses unqualified table name | Report flags this; fix in source schema, then `supaclone resume --step restore` |
| Row count mismatch | Restore was partial | `supaclone resume --step restore` re-runs in single transaction |

---

## Roadmap

### v0.1 — CLI Foundation *(current)*
- [x] OAuth login via browser
- [x] Preflight checks (version, connectivity, disk)
- [x] Schema dump + sanitize + restore
- [x] Data dump + restore (single transaction)
- [x] Sequence sync
- [x] Storage migration
- [x] Edge Functions migration
- [x] Auth user migration
- [x] Checkpoint / resume system
- [x] Row count verification
- [x] Markdown migration report

### v0.2 — Polish & Reliability
- [ ] Interactive TUI wizard (charmbracelet/bubbletea)
- [ ] `--dry-run` mode (full simulation, no writes)
- [ ] Conflict resolution (destination has existing data)
- [ ] Progress bars with ETA for large datasets
- [ ] Windows PowerShell installer
- [ ] Automated test suite against real Supabase projects

### v0.3 — Power Features
- [ ] Partial migration (select specific tables)
- [ ] Schedule recurring syncs (one-way replication)
- [ ] Multi-schema support (not just `public`)
- [ ] Diff mode: show what changed between source and destination
- [ ] Supabase CLI plugin (`supabase migrate copy`)

### v1.0 — Platform
- [ ] Support for plain PostgreSQL (not just Supabase)
- [ ] Support for Neon.tech
- [ ] GUI desktop app (optional, wraps same core engine)

---

## Contributing

Contributions are welcome. If you discover a new edge case — a `pg_dump` output line that breaks restore, a Supabase permission change, a new API behavior — please open an issue or PR.

The most valuable contributions are to `config/sanitize-patterns.yaml` and `docs/troubleshooting.md`. These files are the living knowledge base of Supabase migration edge cases.

---

## License

MIT — free to use, modify, and distribute.

---

## Credits

Built on top of a battle-tested manual migration guide written in May 2026 after going through every edge case the hard way. The guide is embedded in [`docs/migration-guide.md`](docs/migration-guide.md) and remains the authoritative reference for understanding what the tool does under the hood.

**Core dependencies:**
- [`spf13/cobra`](https://github.com/spf13/cobra) — CLI framework
- [`charmbracelet/lipgloss`](https://github.com/charmbracelet/lipgloss) — Terminal UI styling
- [`charmbracelet/bubbletea`](https://github.com/charmbracelet/bubbletea) — Interactive TUI
- PostgreSQL 17 `pg_dump` / `psql` — the actual migration engine

---

<p align="center">
  <sub>Made with care for everyone who has ever lost an afternoon to a Supabase migration.</sub>
</p>
