<project_status>

## ClearData — Project Status

### Current Phase
**Phase 15: Sidebar Logo Polish** — Removed dark rounded-square container from logo display; logo now renders directly as a bare `<img>` without any background box.

### Phase Overview

| Phase | Name | Status |
|---|---|---|
| 1 | Foundation & Test Assets | ✅ Complete |
| 2 | The ClearData Engine (Backend Logic) | ✅ Complete |
| 3 | Dynamic Web UI & Home Dashboard | ✅ Complete |
| 4 | Integration & Polish | ✅ Complete |
| 5 | Enhancement: Filtering, Pagination & Table UX | ✅ Complete |
| 6 | Enhancement: Filter triggers on blur/Enter (not keystroke) | ✅ Complete |
| 7 | Enhancement: Actions column first + item log viewer modal | ✅ Complete |
| 8 | Bugfix: Log viewer modal 404 (Gin router conflict on /rows/:pk/logs) | ✅ Complete |
| 9 | Enhancement: LogViewerModal UPDATE diff — show only changed fields | ✅ Complete |
| 10 | Enhancement: LogViewerModal UI polish — backdrop full-screen, footer, scroll structure, empty→value diff | ✅ Complete |
| 11 | AI Intelligence Layer — Anthropic chat, global search, .env secrets, in-chat table rendering | ✅ Complete |
| 12 | AI Token Overflow Fix — remove config JSON from system prompt, add get_config tool | ✅ Complete |
| 13 | Change Password Feature — POST /api/auth/change-password + ChangePasswordPage UI | ✅ Complete |
| 14 | Sidebar Active User Display — decode JWT `sub` claim, show username below project name, push nav links down | ✅ Complete |

### Phase 5 Tasks

| Task | Assignee | Status |
|---|---|---|
| Backend: Add query params `page`, `page_size`, `filters` (JSON) to `GET /api/sheets/:sheet/rows` | apd-backend-dev | ✅ Done |
| Backend: Apply AND-logic multi-column filter in `ListRows` before pagination | apd-backend-dev | ✅ Done |
| Backend: Return `total`, `page`, `page_size`, `rows` envelope in list response | apd-backend-dev | ✅ Done |
| Frontend: Constrain table height so scroll is inside table, not page | apd-frontend-dev | ✅ Done |
| Frontend: Add pagination controls (prev/next/page numbers) to table pages | apd-frontend-dev | ✅ Done |
| Frontend: Add per-column filter inputs in table header (Excel-style) | apd-frontend-dev | ✅ Done |
| Frontend: On filter/page change, call backend API with new params and re-render | apd-frontend-dev | ✅ Done |

### Phase 1 Tasks (Completed)

| Task | Assignee | Status |
|---|---|---|
| Setup project directory structure (src/backend/, runtime dirs) | apd-backend-dev | ✅ Done |
| Implement Config Parser for JSON Schema | apd-backend-dev | ✅ Done |
| Create sample login.txt, config.json, planilha_alvo.xlsx | apd-backend-dev | ✅ Done |
| Backend reads config and authenticates against login.txt | apd-backend-dev | ✅ Done |

### Phase 1 Review Results
- `go build ./...` — ✅ Exit code 0
- All structs match JSON schema exactly (AppConfig, SheetConfig, ColumnConfig)
- Config parser uses env var `CLEARDATA_CONFIG_PATH` with correct default
- Auth reads `ClearData/login.txt` line-by-line, returns HS256 JWT
- JWT middleware validates Bearer token on protected routes
- `GET /api/config` is JWT-protected — ✅ correct
- `planilha_alvo.xlsx` generated via seed script with 2 sheets + 3 rows each
- `backups/index_backups.json` = `[]`, `logs/index_logs.json` = `{}` — ✅
- No hardcoded sheet/column names in Go source — ✅

### Phase 2 Tasks

| Task | Assignee | Status |
|---|---|---|
| Excel repository with sync.Mutex for all read/write ops | apd-backend-dev | 🔄 Dispatched |
| Primary Key uniqueness validation on insert/update | apd-backend-dev | 🔄 Dispatched |
| CRUD REST API (list, get, create, update, delete) per sheet | apd-backend-dev | 🔄 Dispatched |
| Audit logging (index_logs.json + per-record log files) | apd-backend-dev | 🔄 Dispatched |
| Backup rotation (index_backups.json, max_backups_to_keep) | apd-backend-dev | 🔄 Dispatched |

### Completed Tasks
- Project briefing received from apd-headhunter (2026-03-26)
- Team roster confirmed: apd-project-manager, apd-backend-dev, apd-frontend-dev
- Phase 1 complete and reviewed (2026-03-26)

### Next Steps
- Await Phase 2 completion report from apd-backend-dev
- Review: sync.Mutex on ALL Excel ops, PK validation, backup rotation, log structure
- Advance to Phase 3 (Frontend) upon successful review

### Key Constraints (Always Enforce)
- `sync.Mutex` mandatory for ALL Excel I/O operations
- No hardcoded sheet or column names anywhere (backend or frontend)
- Primary Key uniqueness validated server-side before insert/update
- All test assets must be generated so user can test at any stage
- No SQL database — file-system only (Excel + JSON)

</project_status>
