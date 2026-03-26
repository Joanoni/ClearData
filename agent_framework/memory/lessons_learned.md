<lessons_learned>

## Technical Lessons
Errors related to code, dependencies, commands, and tooling.

| Date | Agent | Error | Solution | Status |
|---|---|---|---|---|
| 2026-03-26 | apd-backend-dev | VSCode shows compiler errors for unresolved imports before `go mod tidy` runs | Compiler errors on freshly written .go files are expected pre-tidy; proceed to run `go mod tidy` then `go build ./...` to confirm real status | ✅ Resolved |
| 2026-03-26 | apd-backend-dev | `go run ./cmd/seed/main.go` must be run from `src/backend/` (module root), not workspace root | Always `cd src/backend` before running any `go` commands; the module root is `src/backend/` | ✅ Resolved |

## Behavioral Lessons
Errors related to APD protocol, message format, and operational rules.

| Date | Agent | Error | Solution | Status |
|---|---|---|---|---|
| 2026-03-26 | apd-backend-dev | Placeholder rows in lessons_learned.md must be replaced, not appended to | Replace the template placeholder row with real entries using apply_diff | ✅ Resolved |
| 2026-03-26 | apd-backend-dev | VSCode reported `excelize.ColumnNameToNum` as undefined before go mod tidy | Pre-tidy compiler errors are expected; replaced with pure-Go colNameToNum/colNumToName helpers to eliminate the dependency entirely | ✅ Resolved |
| 2026-03-26 | apd-backend-dev | crud_handler.go had a deeply-nested string-trimming block for pkVal extraction that caused `fmt` undefined error | Simplify to a single `fmt.Sprintf("%v", data[pkColumnName(sc)])` call; always add `fmt` to imports when using Sprintf | ✅ Resolved |
| 2026-03-26 | apd-backend-dev | grep is not available in cmd.exe on Windows | Use PowerShell `Select-String` or `findstr` instead; or read files directly with read_file tool | ✅ Resolved |
| 2026-03-26 | apd-frontend-dev | npm install and npm run build must be run from src/frontend/ (the package.json root), not workspace root | Always `cd src/frontend` before running any npm commands; the frontend module root is `src/frontend/` | ✅ Resolved |
| 2026-03-26 | apd-backend-dev | `go get <pkg>` run from workspace root does not update `src/backend/go.mod` — the module root is `src/backend/` | Always `cd src/backend` before running `go get`, `go mod tidy`, or `go build`; the Go module root is `src/backend/`, not the workspace root | ✅ Resolved |
| 2026-03-26 | apd-frontend-dev | Vite proxy shorthand `'/api': 'http://localhost:8080'` does not set `changeOrigin: true`, which can cause host header mismatches in some environments | Always use the object form `{ target, changeOrigin: true }` for Vite proxy entries | ✅ Resolved |

</lessons_learned>
