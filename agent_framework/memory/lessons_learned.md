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
| 2026-03-31 | apd-frontend-dev | DynamicTable `hasActions` guard must include `onViewLogs` in its Boolean check, otherwise the Actions column header/spacer is not rendered when only Logs is provided | Always include all action props in the `hasActions = Boolean(onEdit \|\| onDelete \|\| onViewLogs)` expression | ✅ Resolved |
| 2026-03-31 | apd-backend-dev | Gin cannot register a child segment (e.g. `/logs`) under a parameter node (`:pk`) when the parent route already terminates there — the child route is silently unreachable and returns 404 | Move the child route to a sibling path: `GET /sheets/:sheet/logs/:pk` instead of `GET /sheets/:sheet/rows/:pk/logs` | ✅ Resolved |
| 2026-03-31 | apd-backend-dev | Gin router conflict: registering `GET /sheets/:sheet/rows/:pk/logs` after `GET /sheets/:sheet/rows/:pk` causes the child `/logs` segment to be silently unreachable (404) because Gin cannot extend a wildcard parameter node with a static child | Move the logs route to a sibling path that avoids the conflict: `GET /sheets/:sheet/logs/:pk` | ✅ Resolved |
| 2026-03-31 | apd-frontend-dev | For UPDATE log entries, comparing raw values with `!==` can fail on mixed types (e.g. number vs string from JSON); always coerce both sides with `String()` before comparing | Use `String(before[k]) !== String(after[k])` for the diff predicate in LogViewerModal | ✅ Resolved |
| 2026-03-31 | apd-frontend-dev | `fixed inset-0` backdrop can be clipped by parent elements with `overflow: hidden` or stacking contexts; `z-50` may not be sufficient above all layout layers | Use `fixed top-0 left-0 right-0 bottom-0 z-[9999]` explicitly and lock `document.body.style.overflow = 'hidden'` via `useEffect` when modal is open | ✅ Resolved |
| 2026-03-31 | apd-frontend-dev | **Recurring:** Every modal in the app must use the same backdrop/card pattern — `fixed top-0 left-0 right-0 bottom-0 z-[9999]` + body scroll lock + `flex flex-col max-h-[90vh]` card with `flex-shrink-0` header, `overflow-y-auto flex-1` body, `flex-shrink-0` footer. Using `fixed inset-0 z-50` or placing buttons inside the scrollable body are both anti-patterns that will recur. Apply `LogViewerModal.jsx` as the canonical reference for all future modals. | ✅ Resolved |
| 2026-03-31 | apd-frontend-dev | Form action buttons (Cancel/Submit) placed inside a scrollable modal body are hidden when the form is long; they must live in the modal footer outside the scroll container. Use `<form id="dynamic-form">` + `<button type="submit" form="dynamic-form">` to decouple the submit trigger from the form DOM position. | ✅ Resolved |
| 2026-03-31 | apd-frontend-dev | Modal cards without a footer have no visual closure; the rounded-2xl card bottom appears abrupt | Always add a `flex-shrink-0 border-t border-gray-100 rounded-b-2xl` footer as the last child of a `flex flex-col` modal card | ✅ Resolved |
| 2026-03-31 | apd-frontend-dev | In UPDATE diffs, empty→value transitions (before is null/undefined/"") rendered a red strikethrough `—` which is misleading for a field that was simply blank | Detect `isEmpty(before[k])` and render a `bg-green-100 text-green-700` "novo" badge + green value instead of the strikethrough pattern | ✅ Resolved |

</lessons_learned>
