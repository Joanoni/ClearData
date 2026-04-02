<architecture_decisions>

## Record of Significant Decisions
| Date | Decision | Rationale | Impact | Status |
|---|---|---|---|---|
| 2026-04-02 | `app_name` and `logo_path` added to `AppConfig` top-level in `config.json` | Allows any deployment to brand the sidebar without touching source code; logo served as a static asset from Vite `public/` | Backend model + config.json + Sidebar.jsx | ✅ Active |
| 2026-04-02 | Sidebar layout changed from `min-h-screen` flex column to `h-screen` with `flex-shrink-0` header/footer and `flex-1 overflow-y-auto` nav | Fixes the bug where logout/change-password were hidden below the fold on pages with many nav items; sidebar now always fills exactly the viewport height | Sidebar.jsx + App.jsx | ✅ Active |
| 2026-04-02 | App layout root changed from `flex min-h-screen` to `flex h-screen overflow-hidden`; `<main>` uses `overflow-y-auto` | Decouples sidebar scroll from page scroll — sidebar stays fixed while main content scrolls independently | App.jsx | ✅ Active |
| 2026-03-26 | Initial Team Provisioning | Setup of APD environment for ClearData | Global | ✅ Active |
| 2026-03-26 | Three-agent team: project-manager, backend-dev, frontend-dev | Matches the 3-role roster defined in the project briefing; no testers required per Section 8 (No Tests constraint) | Global | ✅ Active |
| 2026-03-26 | No tester agents provisioned | Briefing Section 8 explicitly states "No Tests: Focus on implementation and PM manual review" | Global | ✅ Active |
| 2026-03-26 | Backend scoped to src/backend/, Frontend to src/frontend/ | Standard separation of concerns for a fullstack project | Global | ✅ Active |
| 2026-03-26 | All agent routing resolved at runtime via agents.json | Briefing requires agent instructions must not hardcode slugs; slugs resolved from registry | Global | ✅ Active |

| 2026-03-26 | JWT secret hardcoded as constant in Phase 1 | Phase 1 scope only; must be moved to env var in Phase 2 | auth handler, middleware | ✅ Active |
| 2026-03-26 | GET /api/config is JWT-protected | Config exposes schema structure; should not be public | main.go protected group | ✅ Active |
| 2026-03-26 | Seed script at src/backend/cmd/seed/main.go | Standalone one-shot generator; not part of server binary | cmd/seed/main.go | ✅ Active |
| 2026-03-26 | loginFilePath resolved relative to CWD (./ClearData/login.txt) | Server must be run from workspace root; consistent with config.json path resolution | handlers/auth.go | ✅ Active |

| 2026-03-26 | ExcelRepository uses pure-Go column name conversion (colNameToNum/colNumToName) instead of excelize.ColumnNameToNum | excelize v2.8.1 ColumnNameToNum caused undefined symbol in VSCode pre-tidy; pure-Go impl avoids the dependency entirely | repository/excel_repository.go | ✅ Active |
| 2026-03-26 | BackupService shares ExcelRepository mutex via GetMu() | Backup reads the xlsx file; must hold the same lock to prevent concurrent access | services/backup_service.go | ✅ Active |
| 2026-03-26 | CRUD handlers use error prefix strings (not_found:, duplicate_pk:) for semantic error detection | Avoids sentinel error variables across packages; simple and readable | repository/excel_repository.go, handlers/crud_handler.go | ✅ Active |
| 2026-03-26 | planilha_alvo.xlsx copied to workspace root | config.json references ./planilha_alvo.xlsx relative to CWD (workspace root); server must run from workspace root | workspace root | ✅ Active |

| 2026-03-26 | Frontend: ConfigContext fetches GET /api/config once after auth, shared via React context | Avoids redundant API calls; all dynamic components (Sidebar, SheetPage, DynamicForm) read from the same cached config | context/ConfigContext.jsx | ✅ Active |
| 2026-03-26 | Frontend: SheetPage uses decodeURIComponent on :sheetName param before all API calls | Sheet names may contain non-ASCII chars (e.g. "Clientes"); URL encoding must be decoded before use as API path segment | pages/SheetPage.jsx | ✅ Active |
| 2026-03-26 | Frontend: DynamicForm initializes all fields from initialData on mount via useEffect | Ensures edit mode pre-fills correctly even when columns change between renders | components/DynamicForm.jsx | ✅ Active |
| 2026-03-26 | Frontend: Vite proxy /api → http://localhost:8080 in dev; build output to dist/ | Standard Vite pattern; avoids CORS in dev; production serving handled by backend or reverse proxy | vite.config.js | ✅ Active |

| 2026-03-31 | Frontend: Actions column moved to first position in DynamicTable | Improves UX — action buttons are immediately visible without scrolling right on wide tables | components/DynamicTable.jsx | ✅ Active |
| 2026-03-31 | Frontend: LogViewerModal fetches GET /api/sheets/:sheet/rows/:pk/logs on open; reverses array for newest-first display | Log entries are stored oldest-first in backend; reversing client-side avoids backend change | components/LogViewerModal.jsx | ✅ Active |
| 2026-03-31 | Frontend: logModal state in SheetPage uses { open, pkValue } shape | Allows clean reset to { open: false, pkValue: null } on close without separate state vars | pages/SheetPage.jsx | ✅ Active |
| 2026-03-31 | Frontend: Edit/Add New modal refactored to match LogViewerModal pattern — fixed top-0 left-0 right-0 bottom-0 z-[9999] backdrop, flex flex-col card, flex-shrink-0 header/footer, overflow-y-auto flex-1 body, body scroll lock via useEffect | Eliminates backdrop clipping bug; DynamicForm footer buttons removed; form uses id="dynamic-form" so footer Submit button triggers via form= attribute; edit header shows PK value in purple | pages/SheetPage.jsx, components/DynamicForm.jsx | ✅ Active |

| 2026-03-31 | AI layer uses provider interface `AIProvider` with `AnthropicProvider` as first implementation (raw HTTP, no SDK) | Allows swapping providers (OpenAI, Gemini, etc.) without touching handler logic | services/ai_service.go | ✅ Active |
| 2026-03-31 | Anthropic model set to `claude-sonnet-4-5` | Specified by user; change `anthropicModel` constant in ai_service.go to swap | services/ai_service.go | ✅ Active |
| 2026-03-31 | AI tools are read-only: `list_rows`, `get_row`, `global_search` | User requirement: AI must not create, update, or delete data | handlers/ai_handler.go | ✅ Active |
| 2026-03-31 | Agentic loop capped at 10 iterations | Prevents infinite loops if AI keeps calling tools | handlers/ai_handler.go | ✅ Active |
| 2026-03-31 | `table` payload in chat response uses `show_in_list` filter for `list_rows`, all columns for `global_search` | Consistent with existing table page behavior; global search shows all columns since it spans multiple sheets | handlers/ai_handler.go | ✅ Active |
| 2026-03-31 | `global_search` adds `_sheet` column to table output | Identifies which sheet each result came from when results span multiple sheets | handlers/ai_handler.go | ✅ Active |
| 2026-03-31 | All secrets and config paths loaded from `.env` via `godotenv.Load(".env")` at startup | User requirement: no raw env vars, everything in .env file | main.go, config/secrets.go | ✅ Active |
| 2026-03-31 | `GlobalSearchHandler` is a standalone `gin.HandlerFunc` factory, not a method on `CRUDHandler` | `SearchService` is not a dependency of `CRUDHandler`; avoids coupling | handlers/ai_handler.go, main.go | ✅ Active |
| 2026-03-31 | `ChatTable.jsx` is a separate read-only component from `DynamicTable.jsx` | AI chat table needs no actions/filters/pagination; reusing DynamicTable would require many null-prop guards | components/ChatTable.jsx | ✅ Active |
| 2026-03-31 | `AIPage.jsx` sends full conversation history on every request | Anthropic API is stateless; full history required for context continuity | pages/AIPage.jsx | ✅ Active |

| 2026-04-01 | ChangePassword route registered directly on router with inline JWTAuth() middleware instead of inside the protected group | Route path `/api/auth/change-password` sits under `/api/auth/` namespace alongside login; using inline middleware keeps auth routes co-located while still enforcing JWT | handlers/auth.go, main.go | ✅ Active |
| 2026-04-01 | ChangePassword reads login.txt line-by-line, rewrites only the matching `username:password` line, preserves blank lines and `#` comments | Consistent with existing validateCredentials pattern; atomic rewrite via os.WriteFile avoids partial-write corruption | handlers/auth.go | ✅ Active |
| 2026-04-01 | `apiClient` patched with `skipAuthRedirect: true` config option to suppress the 401→/login redirect for the change-password endpoint | The backend returns 401 when the current password is wrong — not an expired token; without this flag the interceptor would log the user out on a wrong-password attempt | api/client.js, pages/ChangePasswordPage.jsx | ✅ Active |
| 2026-04-01 | ChangePasswordPage uses a centered card inside AppLayout (not full-screen like LoginPage) with `min-h-[calc(100vh-4rem)]` flex centering | Consistent with being an authenticated page inside the sidebar layout; mirrors LoginPage card style but scoped to the main content area | pages/ChangePasswordPage.jsx | ✅ Active |

| 2026-04-01 | `AuthContext` derives `username` from JWT `sub` claim via `atob` on the base64url middle segment; exposed as `username` in context value; computed with `useMemo` keyed on `token` | No library needed — `atob` + `JSON.parse` is sufficient for HS256 JWTs; `useMemo` avoids re-decoding on unrelated renders | context/AuthContext.jsx | ✅ Active |
| 2026-04-01 | Sidebar header shows "ClearData" + `👤 {username}` second line (`text-gray-400 text-xs mt-1`); nav top padding changed from `py-4` to `pt-6 pb-4` | Provides visual identity of the logged-in user without adding a separate UI element; conditional render (`username &&`) handles null gracefully | components/Sidebar.jsx | ✅ Active |

### Design Patterns
- Dynamic schema: all backend and frontend behavior derived from config.json at runtime
- Concurrency: sync.Mutex wraps all Excel I/O operations
- File-system storage: Excel + JSON logs/backups, no SQL database for V1
- Phase-gated delivery: PM reviews each phase before advancing

</architecture_decisions>
