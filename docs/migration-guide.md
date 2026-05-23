# Migration Guide — Technical Reference

> This document is the authoritative technical reference for how `supaclone` performs each migration step under the hood.
> It is based on a battle-tested manual migration process developed in May 2026 after going through every edge case the hard way.
> Every decision here has a reason. Read the "Why" column before changing anything.

---

## Table of Contents

1. [Overview](#overview)
2. [Pre-flight Checklist](#pre-flight-checklist)
3. [Environment Setup](#environment-setup)
4. [Migration Steps](#migration-steps)
5. [Verification](#verification)
6. [Post-Migration Tasks](#post-migration-tasks)
7. [Troubleshooting](#troubleshooting)
8. [Rollback Plan](#rollback-plan)
9. [Security Notes](#security-notes)
10. [Appendix: Useful Queries](#appendix-useful-queries)

---

## Overview

### What this guide covers

- Dumping the **schema** (tables, views, indexes, triggers, foreign keys, functions, sequences, RLS policies) from a source Supabase project
- Dumping the **data** from all tables in the `public` schema
- Sanitizing the dump files to remove lines that break on a fresh Supabase project
- Restoring both into a brand-new Supabase project on a different account
- Migrating Storage, Edge Functions, and Auth users via the Supabase Management API
- Configuring the destination project (timezone, sequences, extensions)
- Verifying the migration with row-count comparisons and spot checks

### What is NOT covered by `pg_dump` / `psql`

These components require the Supabase Management API and are handled by `supaclone` separately:

| Component | Why pg_dump can't handle it | How supaclone handles it |
|-----------|----------------------------|--------------------------|
| Auth users | `auth` schema is Supabase-internal | Supabase Admin API |
| Auth passwords | Never exposed, not even via API | Users must reset — documented in report |
| Storage buckets & files | Object storage, not PostgreSQL | Supabase Storage API |
| Edge Functions | Deno runtime code, not SQL | Supabase Management API |
| Vault secrets | Encrypted at rest, not readable | Names listed in report for manual recreation |
| Realtime config | Project-level setting | Exported as JSON for manual import |

### Estimated time

| Project size | Estimated time |
|---|---|
| Small (< 1,000 rows) | 15–20 minutes |
| Medium (< 10,000 rows) | 30–45 minutes |
| Large (< 100,000 rows) | 1–2 hours |
| First time running | Add 30 minutes for reading and troubleshooting |

---

## Pre-flight Checklist

Before touching anything, confirm all of the following:

| # | Item | Why |
|---|------|-----|
| 1 | Owner-level access to both source and destination Supabase accounts | Required to dump from one and restore to the other |
| 2 | Source project is **healthy and not paused** | Free-tier projects pause after 7 days of inactivity |
| 3 | Source database password known (or reset it) | Required for `pg_dump` |
| 4 | `pg_dump` and `psql` version matches the Supabase server version (currently **PostgreSQL 17**) | Version mismatch causes immediate failure |
| 5 | At least **200 MB free disk space** | Dumps can be several hundred MB depending on data and storage |
| 6 | Source project will **not be modified** during migration | This is a copy, not a transfer — the source is read-only throughout |
| 7 | Passwords stored in a password manager, not in shell history | Credentials must be handled securely |

---

## Environment Setup

### Install PostgreSQL 17 client tools

You need `pg_dump` and `psql` matching the **exact** PostgreSQL version of the Supabase server. Using an older version will fail with `server version mismatch`.

**macOS (Homebrew):**
```bash
brew install postgresql@17
echo 'export PATH="/opt/homebrew/opt/postgresql@17/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

**Linux (Ubuntu/Debian):**
```bash
sudo sh -c 'echo "deb http://apt.postgresql.org/pub/repos/apt $(lsb_release -cs)-pgdg main" > /etc/apt/sources.list.d/pgdg.list'
wget --quiet -O - https://www.postgresql.org/media/keys/ACCC4CF8.asc | sudo apt-key add -
sudo apt update
sudo apt install postgresql-client-17
```

**Windows:**
Download the PostgreSQL 17 installer from [postgresql.org/download/windows](https://www.postgresql.org/download/windows/) and install **Command Line Tools only**. Add the `bin/` folder to your PATH.

### Verify installation
```bash
pg_dump --version
psql --version
# Both must report: (PostgreSQL) 17.x
```

### Create a working directory
```bash
mkdir -p ~/supaclone-migration/PROJECT_NAME
cd ~/supaclone-migration/PROJECT_NAME
```

---

## Migration Steps

### Step 1 — Get the source connection string

1. Log in to Supabase Dashboard with the **source account**
2. Open the source project → click **Connect** at the top
3. Choose the **Session pooler** tab

> ⚠️ **Do NOT use the Direct connection string.**
> Direct connection requires IPv6, which most networks, home routers, and CI/CD platforms do not support.
> Session Pooler works over IPv4 and is the correct choice for `pg_dump`.

Note these values:
- `host` — looks like `aws-X-REGION.pooler.supabase.com`
- `port` — `5432`
- `database` — `postgres`
- `user` — `postgres.PROJECT_REF` (note: includes the project reference, not just `postgres`)

Set the password as an environment variable — never type it inline in commands:
```bash
export SOURCE_PW='your_source_password'
```

### Step 2 — Test the source connection

```bash
PGPASSWORD="$SOURCE_PW" psql \
  -h aws-X-REGION.pooler.supabase.com \
  -p 5432 \
  -U postgres.SOURCE_PROJECT_REF \
  -d postgres \
  -c "SELECT current_user, current_database(), version();"
```

**Expected output:** one row showing the user, `postgres` as the database, and `PostgreSQL 17.x`.

If this fails, see [Troubleshooting](#troubleshooting) before continuing.

### Step 3 — Dump the schema

```bash
PGPASSWORD="$SOURCE_PW" pg_dump \
  -h aws-X-REGION.pooler.supabase.com \
  -p 5432 \
  -U postgres.SOURCE_PROJECT_REF \
  -d postgres \
  --schema-only \
  --no-owner \
  --no-privileges \
  --schema=public \
  -f schema.sql
```

**Flag reference:**

| Flag | Purpose | Why it matters |
|------|---------|----------------|
| `--schema-only` | Structure only, no data | Separates schema restore from data restore for better error isolation |
| `--no-owner` | Omit `ALTER TABLE ... OWNER TO` commands | The `postgres` role on the destination is not superuser; ownership commands would fail |
| `--no-privileges` | Skip `GRANT` / `REVOKE` commands | Supabase manages its own internal grants; overriding them breaks RLS and the API |
| `--schema=public` | Only the `public` schema | Leaves Supabase-internal schemas (`auth`, `storage`, `realtime`, `vault`) untouched |

### Step 4 — Sanitize the schema dump

`pg_dump` outputs several statements that will fail on a fresh Supabase project. They must be removed before restore.

```bash
sed -E \
  -e '/^\\restrict/d' \
  -e '/^\\unrestrict/d' \
  -e '/^CREATE SCHEMA public;/d' \
  -e '/^COMMENT ON SCHEMA public/d' \
  schema.sql > schema_clean.sql
```

**Why each line is removed:**

| Pattern | Reason |
|---------|--------|
| `\restrict` / `\unrestrict` | `psql` 17 meta-commands. Not actual SQL. Cause `psql` to error in older clients and are unnecessary for this restore. |
| `CREATE SCHEMA public;` | The `public` schema already exists on every Supabase project. Running this again raises a "schema already exists" error. |
| `COMMENT ON SCHEMA public` | Modifying the comment on the `public` schema requires permissions that the `postgres` role does not have on Supabase. |

> **Maintainer note:** If a new version of PostgreSQL or `pg_dump` starts emitting new problematic patterns, add them to `config/sanitize-patterns.yaml` — no code change required.

### Step 5 — Dump the data

```bash
PGPASSWORD="$SOURCE_PW" pg_dump \
  -h aws-X-REGION.pooler.supabase.com \
  -p 5432 \
  -U postgres.SOURCE_PROJECT_REF \
  -d postgres \
  --data-only \
  --no-owner \
  --no-privileges \
  --schema=public \
  -f data.sql
```

### Step 6 — Prepare the data dump for restore

`pg_dump` adds `ALTER TABLE ... DISABLE TRIGGER ALL` statements to the data dump. On Supabase, disabling system triggers requires superuser privileges that the `postgres` role does not have. This causes a `permission denied: "RI_ConstraintTrigger_..." is a system trigger` error.

The solution is to wrap the dump with `session_replication_role = replica`, which PostgreSQL allows without superuser:

```bash
{
  echo "SET session_replication_role = replica;"
  cat data.sql
  echo "SET session_replication_role = DEFAULT;"
} > data_final.sql
```

**What this does:**

- `session_replication_role = replica` tells PostgreSQL to skip user-defined triggers and foreign key constraint checks for the duration of this session
- This means rows can be inserted in any order without foreign key violations, which is important when restoring tables with circular or complex FK relationships
- After all data is loaded, `session_replication_role = DEFAULT` restores normal trigger behavior
- This is safe for data-only restores. Do not use it for schema migrations.

### Step 7 — Create the destination project

1. Log in to Supabase with the **destination account**
2. **New Project** with these settings:
   - **Database Password:** click "Generate a password" and save it immediately in your password manager
   - **Region:** same region as source for lower latency (optional but recommended)
3. Wait 2–3 minutes for provisioning. Confirm **Status: Healthy** before proceeding.

Set the destination password:
```bash
export DEST_PW='your_destination_password'
```

### Step 8 — Test the destination connection

```bash
PGPASSWORD="$DEST_PW" psql \
  -h aws-Y-REGION.pooler.supabase.com \
  -p 5432 \
  -U postgres.DEST_PROJECT_REF \
  -d postgres \
  -c "SELECT current_user, current_database(), version();"
```

If this fails with `tenant/user not found`, wait another 2 minutes — the project is still initializing.

### Step 9 — Restore the schema

```bash
PGPASSWORD="$DEST_PW" psql \
  -h aws-Y-REGION.pooler.supabase.com \
  -p 5432 \
  -U postgres.DEST_PROJECT_REF \
  -d postgres \
  -v ON_ERROR_STOP=1 \
  -f schema_clean.sql
```

**Expected output:** a stream of `CREATE TABLE`, `CREATE VIEW`, `CREATE INDEX`, `ALTER TABLE`, `CREATE TRIGGER`, `CREATE FUNCTION` messages. No `ERROR` lines.

`-v ON_ERROR_STOP=1` halts immediately on the first error. Without it, errors scroll past silently and the restore appears to succeed.

### Step 10 — Restore the data

```bash
PGPASSWORD="$DEST_PW" psql \
  -h aws-Y-REGION.pooler.supabase.com \
  -p 5432 \
  -U postgres.DEST_PROJECT_REF \
  -d postgres \
  -v ON_ERROR_STOP=1 \
  --single-transaction \
  -f data_final.sql
```

**Expected output:** a stream of `COPY N` lines (row count per table), followed by `setval` lines (sequence resets), and a final `SET` line.

**Why `--single-transaction`:** wraps the entire restore in one transaction. If anything fails, **nothing is committed** — the destination stays clean and you can fix the issue and retry without partial data.

---

## Verification

### Compare row counts between source and destination

Run this query against **both** databases and compare results line by line:

```sql
SELECT
  table_name,
  (xpath('/row/c/text()',
    query_to_xml(format('SELECT COUNT(*) AS c FROM public.%I', table_name), false, true, '')
  ))[1]::text::int AS row_count
FROM information_schema.tables
WHERE table_schema = 'public'
  AND table_type = 'BASE TABLE'
ORDER BY table_name;
```

**Expected:** every row count matches exactly between source and destination.

### Verify views exist and are queryable

```sql
SELECT table_name FROM information_schema.views WHERE table_schema = 'public';
```

### Spot-check a critical record

```sql
SELECT * FROM your_critical_table WHERE id = SOME_ID LIMIT 1;
```

Pick a row you know exists on the source and confirm it appears identically on the destination.

---

## Post-Migration Tasks

### 1. Set the database timezone

By default, Supabase Postgres uses UTC. To use a local timezone for `NOW()` and `created_at` defaults:

```bash
PGPASSWORD="$DEST_PW" psql -h DEST_HOST -p 5432 -U DEST_USER -d postgres -c "
ALTER DATABASE postgres SET timezone TO 'Africa/Algiers';
ALTER ROLE postgres      SET timezone TO 'Africa/Algiers';
ALTER ROLE authenticator SET timezone TO 'Africa/Algiers';
ALTER ROLE anon          SET timezone TO 'Africa/Algiers';
ALTER ROLE authenticated SET timezone TO 'Africa/Algiers';
ALTER ROLE service_role  SET timezone TO 'Africa/Algiers';
"
```

**Why both `DATABASE` and `ROLE`?**
The Session Pooler reuses connections from a pool. A pooled connection may not pick up `ALTER DATABASE` defaults if it was opened before the change. Setting it on each role ensures every new connection — regardless of how it connects — starts with the correct timezone.

**Verify with a fresh connection:**
```bash
PGPASSWORD="$DEST_PW" psql -h DEST_HOST -p 5432 -U DEST_USER -d postgres -c "SELECT NOW();"
# Output should show correct timezone offset, e.g. +01 for Algiers
```

**About existing data:**
Migrated rows keep their `created_at` values as UTC literals. If columns are `timestamp without time zone`, those values are now interpreted as local time by the server. If this causes display issues, a one-time `UPDATE` to shift timestamps may be needed. All new rows going forward will be correct.

### 2. Update API keys in client apps

The destination project has completely different API keys. Update every client with values from **Project Settings → API Keys**:

- New project URL: `https://NEW_PROJECT_REF.supabase.co`
- New `anon` (public) key
- New `service_role` (secret) key

### 3. Update database credentials in integrations

Any automation tool (n8n, Make, Zapier, etc.) connecting directly to Postgres must be updated with the new host, user, and password.

### 4. Recreate Vault secrets

Vault secrets cannot be read via API. The migration report lists all secret names found on the source. Recreate them at **Dashboard → Vault** on the destination.

### 5. Reset Auth user passwords

Auth users are migrated (email, metadata, roles) but passwords cannot be. Send users to the password reset flow:
```
https://NEW_PROJECT_REF.supabase.co/auth/v1/recover
```
Or trigger password reset emails from the Auth admin panel.

### 6. Run end-to-end smoke tests

- Reads work
- Writes work
- Triggers fire correctly
- Views return expected data
- Timezone-sensitive fields show correct values
- Auth login flow works (after password reset)
- Storage file URLs resolve correctly
- Edge Functions respond correctly

### 7. Archive migration artifacts

Save the working directory to a secure location — cloud storage or a private repo. These files are useful for:
- Future migrations of the same project
- Disaster recovery if the destination is accidentally deleted

**Never commit dump files to public repos.** They contain all production data.

---

## Troubleshooting

### `pg_dump: error: server version mismatch`

**Cause:** The installed `pg_dump` is older than the Supabase server version.

**Fix:** Install PostgreSQL 17 client tools and verify with `pg_dump --version`. `supaclone preflight` shows the exact install command for your OS.

---

### `could not translate host name "db.PROJECT_REF.supabase.co"`

**Cause:** Using the Direct connection string, which requires IPv6. Most networks don't support it.

**Fix:** Use the **Session Pooler** connection string (`aws-X-REGION.pooler.supabase.com`). `supaclone` always uses Session Pooler by default.

---

### `FATAL: password authentication failed`

Three possible causes:

1. Wrong password — reset from **Project Settings → Database → Reset database password**
2. Using `-U postgres` instead of `-U postgres.PROJECT_REF` — Session Pooler requires the full user including project reference
3. Special characters in the password mangled by the shell — always use `PGPASSWORD='...'` as a separate variable with single quotes

---

### `FATAL: tenant/user postgres.XXXX not found`

**Cause:** Destination project still initializing, or the user string has a typo.

**Fix:** Wait 2–3 minutes after project creation. Re-copy the user string from the Supabase dashboard exactly.

---

### `permission denied: "RI_ConstraintTrigger_..." is a system trigger`

**Cause:** The data dump includes `ALTER TABLE ... DISABLE TRIGGER ALL`, which requires superuser.

**Fix:** The `data_final.sql` wrapping in Step 6 (`session_replication_role = replica`) prevents this. If you see this error, ensure you are restoring from `data_final.sql` and not `data.sql` directly.

---

### `ERROR: relation "TABLE_NAME" does not exist` during data restore

**Cause:** A function or trigger references a table without the `public.` schema prefix (e.g., `chat_sessions` instead of `public.chat_sessions`). At restore time, `search_path` is empty, so the unqualified name cannot be resolved.

**Fix:**
- **For the migration:** the `session_replication_role = replica` wrapper skips trigger execution during restore, which sidesteps this error.
- **Permanent fix:** edit the function to use `public.table_name` and redeploy. `supaclone` flags all such functions in the migration report.

---

### Row counts don't match

**Possible causes:**

1. **Restore was interrupted.** Without `--single-transaction`, partial data may have been committed. Truncate the affected tables and re-run. With `supaclone`, use `supaclone resume --step restore`.
2. **Source changed during dump.** Writes to the source mid-migration mean the destination is slightly behind. Re-dump from the source.
3. **FK violation aborted a `COPY`.** Check restore output for errors. The `session_replication_role = replica` wrapper should prevent this.

---

### `SHOW timezone` returns UTC after `ALTER DATABASE`

**Cause:** The Session Pooler serves cached connections that don't pick up new database-level defaults.

**Fix:** Apply timezone settings to all roles (see Post-Migration Tasks, step 1). A fresh connection after setting roles will use the correct timezone.

---

## Rollback Plan

### Scenario 1: Restore failed partway through

Because `--single-transaction` was used, nothing was committed. The destination is in its original state. Identify the error, fix it, and re-run:

```bash
supaclone resume --step restore
```

### Scenario 2: Restore succeeded but data is wrong

Truncate all destination tables and re-run from the restore step:

```sql
-- Run on DESTINATION ONLY
DO $$
DECLARE r record;
BEGIN
  FOR r IN (SELECT tablename FROM pg_tables WHERE schemaname = 'public') LOOP
    EXECUTE 'TRUNCATE TABLE public.' || quote_ident(r.tablename) || ' RESTART IDENTITY CASCADE;';
  END LOOP;
END $$;
```

Then:
```bash
supaclone resume --step restore
```

### Scenario 3: Abandon the destination entirely

The source was never modified. Delete the destination project from the Supabase Dashboard, create a new one, and re-run from Step 7.

```bash
supaclone resume --step restore  # after creating a new destination project
```

### Scenario 4: Source was accidentally modified

- **Free tier:** no automatic backup. Contact Supabase support — assume the modification is permanent.
- **Pro tier:** restore from the daily backup via Dashboard → Database → Backups.

> **Prevention:** `supaclone` enforces read-only access to the source throughout the migration. Write operations against the source are not possible through the tool.

---

## Security Notes

### Password handling
- Never commit a database password to git, public or private
- Never paste a password in a chat, ticket, or shared document
- Store passwords in a password manager (1Password, Bitwarden)
- Use `PGPASSWORD` environment variable — never embed in connection URLs
- If a password is accidentally exposed, reset it immediately from the Supabase Dashboard

### Dump files
`schema.sql` contains only structure and is mostly safe to share for debugging.

`data.sql` and `data_final.sql` contain **all production data**, potentially including personal information. Treat them as production backups:
- Store encrypted if possible
- Delete local copies after migration is verified
- If your jurisdiction has data protection laws (GDPR, Algeria's Law 18-07, etc.), dump files are personal data — handle accordingly

### Rotate passwords after migration

After a successful migration, rotate both source and destination database passwords, especially if either was displayed or shared during the process.

---

## Appendix: Useful Queries

### Count rows in all public tables

```sql
SELECT
  table_name,
  (xpath('/row/c/text()',
    query_to_xml(format('SELECT COUNT(*) AS c FROM public.%I', table_name), false, true, '')
  ))[1]::text::int AS row_count
FROM information_schema.tables
WHERE table_schema = 'public'
  AND table_type = 'BASE TABLE'
ORDER BY table_name;
```

### List all tables, views, and their types

```sql
SELECT table_name, table_type
FROM information_schema.tables
WHERE table_schema = 'public'
ORDER BY table_type, table_name;
```

### List all foreign key relationships

```sql
SELECT
  tc.table_name  AS from_table,
  kcu.column_name AS from_column,
  ccu.table_name  AS to_table,
  ccu.column_name AS to_column
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu
  ON tc.constraint_name = kcu.constraint_name
JOIN information_schema.constraint_column_usage AS ccu
  ON ccu.constraint_name = tc.constraint_name
WHERE tc.constraint_type = 'FOREIGN KEY'
  AND tc.table_schema = 'public';
```

### List all indexes

```sql
SELECT schemaname, tablename, indexname, indexdef
FROM pg_indexes
WHERE schemaname = 'public'
ORDER BY tablename, indexname;
```

### List all triggers

```sql
SELECT
  event_object_table AS table_name,
  trigger_name,
  event_manipulation,
  action_timing
FROM information_schema.triggers
WHERE trigger_schema = 'public'
ORDER BY event_object_table, trigger_name;
```

### List all functions and their definitions

```sql
SELECT
  routine_name,
  routine_type,
  data_type AS return_type
FROM information_schema.routines
WHERE routine_schema = 'public'
ORDER BY routine_type, routine_name;
```

### Reset all sequences to match max IDs

Run this after any manual data load to resync sequences:

```sql
DO $$
DECLARE r record;
BEGIN
  FOR r IN (
    SELECT
      pg_get_serial_sequence(quote_ident(table_schema) || '.' || quote_ident(table_name), column_name) AS seq,
      table_name,
      column_name
    FROM information_schema.columns
    WHERE table_schema = 'public'
      AND column_default LIKE 'nextval%'
  ) LOOP
    IF r.seq IS NOT NULL THEN
      EXECUTE format(
        'SELECT setval(%L, COALESCE((SELECT MAX(%I) FROM public.%I), 1), true);',
        r.seq, r.column_name, r.table_name
      );
    END IF;
  END LOOP;
END $$;
```

### Detect functions with unqualified table references

Use this query on the source to find functions that may cause `relation does not exist` errors during restore:

```sql
SELECT
  routine_name,
  routine_definition
FROM information_schema.routines
WHERE routine_schema = 'public'
  AND routine_definition NOT LIKE '%public.%'
  AND routine_definition LIKE '%FROM %'
ORDER BY routine_name;
```

---

## Quick Reference Cheat Sheet

```bash
# Set passwords
export SOURCE_PW='source_password'
export DEST_PW='destination_password'

# Dump schema
PGPASSWORD="$SOURCE_PW" pg_dump -h SOURCE_HOST -p 5432 -U SOURCE_USER -d postgres \
  --schema-only --no-owner --no-privileges --schema=public -f schema.sql

# Sanitize schema
sed -E \
  -e '/^\\restrict/d' -e '/^\\unrestrict/d' \
  -e '/^CREATE SCHEMA public;/d' \
  -e '/^COMMENT ON SCHEMA public/d' \
  schema.sql > schema_clean.sql

# Dump data
PGPASSWORD="$SOURCE_PW" pg_dump -h SOURCE_HOST -p 5432 -U SOURCE_USER -d postgres \
  --data-only --no-owner --no-privileges --schema=public -f data.sql

# Wrap data with replica role
{ echo "SET session_replication_role = replica;"; cat data.sql; echo "SET session_replication_role = DEFAULT;"; } > data_final.sql

# Restore schema
PGPASSWORD="$DEST_PW" psql -h DEST_HOST -p 5432 -U DEST_USER -d postgres \
  -v ON_ERROR_STOP=1 -f schema_clean.sql

# Restore data
PGPASSWORD="$DEST_PW" psql -h DEST_HOST -p 5432 -U DEST_USER -d postgres \
  -v ON_ERROR_STOP=1 --single-transaction -f data_final.sql

# Set timezone (example: Algeria)
PGPASSWORD="$DEST_PW" psql -h DEST_HOST -p 5432 -U DEST_USER -d postgres -c "
ALTER DATABASE postgres  SET timezone TO 'Africa/Algiers';
ALTER ROLE postgres       SET timezone TO 'Africa/Algiers';
ALTER ROLE authenticator  SET timezone TO 'Africa/Algiers';
ALTER ROLE anon           SET timezone TO 'Africa/Algiers';
ALTER ROLE authenticated  SET timezone TO 'Africa/Algiers';
ALTER ROLE service_role   SET timezone TO 'Africa/Algiers';"
```

---

*Tested with Supabase (free tier) running PostgreSQL 17, May 2026.*
*Update this document every time a new edge case is discovered or Supabase changes behavior.*
