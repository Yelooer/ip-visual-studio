# Desensitization Progress

Last updated: 2026-06-09 10:17 +08:00

## Current Status

- Workspace: `<workspace>`
- Git status: `git status --short` failed with `fatal: not a git repository`; `.git` exists but appears incomplete.
- Targeted scan and cleanup completed for key configs, compose files, frontend entry points, Go handlers, Python legacy settings, SQL/database files, and generated/runtime data locations.

## Initial Findings

- Runtime/generated data directories found:
  - `storage/`
  - `pythonbackend/media/`
  - `pythonbackend/data/`
  - `.tmp/`
  - `dist/`
  - `frontend/node_modules/`
- SQL/database files found:
  - `videos.sql`
  - `docker/mysql/02-normalize-local-urls.sql`
  - `pythonbackend/*.db`
  - `pythonbackend/data/*.db`
- Local logs/build artifacts found:
  - `example-prompt-file.txt`
  - `handler.test`
  - `pythonbackend/runserver.*.log`
  - Python `__pycache__/` files
- Key config files currently use empty or placeholder API keys; no real API key, password, token, or target company/industry term was found in the targeted text scans.
- `videos.sql` is schema-only and has no `INSERT INTO` rows; its local dump metadata was sanitized.
- `frontend/src/output.css` is generated CSS and was removed from the application entry import so it can be treated as generated output.
- Test-only `sk-*` placeholder strings in `pythonbackend/apps/models/tests/test_vendor_batch.py` were renamed to non-secret-looking placeholders.
- Removed generated/runtime content from the workspace: `.tmp/`, `dist/`, `storage/`, `pythonbackend/media/`, `pythonbackend/data/`, root `1.png`/`2.png`, `handler.test`, `log.txt`, legacy runserver logs/database files, `frontend/node_modules/`, Python `__pycache__/`, `*.pyc`, and random backup suffix files.
- Kept `pythonbackend/apps/models/test.jpeg` intentionally because `pythonbackend/apps/models/services.py` uses it as a default test image fixture.
- Verification passed: `go test ./...`, `npm ci`, and `npm run build`. The regenerated `dist/` and `frontend/node_modules/` outputs were removed after the frontend build check.
- Frontend dependency/build caveats remain: `npm ci` reported 31 audit findings, and the build reported webpack asset-size warnings plus stale Browserslist/caniuse-lite baseline data.

## Todo

- [x] Create this progress file for resumable work.
- [x] Inspect key config, compose, backend, frontend, and Python settings files.
- [x] Remove or sanitize API keys, secrets, passwords, tokens, and sensitive runtime parameters found in text files.
- [x] Remove sensitive industry/company terms from source and docs where found by targeted scans.
- [x] Empty SQL dump data and remove binary database files from publishable content.
- [x] Remove runtime media, logs, caches, build output, and dependency directories that should not be uploaded.
- [x] Update ignore rules to keep generated data out of GitHub.
- [x] Run final sensitive-pattern scan and record remaining caveats.

## Notes For Resume

Cleanup is complete as of the timestamp above. If work resumes later, rerun the final scans and verification commands because generated artifacts can reappear after tests, builds, or local server runs.
