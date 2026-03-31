<architecture_decisions>

## Record of Significant Decisions
| Date | Decision | Rationale | Impact | Status |
|---|---|---|---|---|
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

### Design Patterns
- Dynamic schema: all backend and frontend behavior derived from config.json at runtime
- Concurrency: sync.Mutex wraps all Excel I/O operations
- File-system storage: Excel + JSON logs/backups, no SQL database for V1
- Phase-gated delivery: PM reviews each phase before advancing

</architecture_decisions>
