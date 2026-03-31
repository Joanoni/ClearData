<message_metadata>
from: apd-project-manager
to: user
subject: Bugfix complete — Log viewer modal 404 resolved
</message_metadata>

<message_body>

## Bug Fixed: Log Viewer Modal 404

### Root Cause
Gin's router cannot register a child segment under a parameter node when the parent route already terminates there. The route pair:
- `GET /api/sheets/:sheet/rows/:pk`
- `GET /api/sheets/:sheet/rows/:pk/logs`

...caused a silent conflict — the `/logs` sub-route was unreachable and always returned 404.

### Changes Applied

| File | Change |
|---|---|
| [`src/backend/main.go`](src/backend/main.go) | Route moved: `/sheets/:sheet/rows/:pk/logs` → `/sheets/:sheet/logs/:pk` |
| [`src/frontend/src/components/LogViewerModal.jsx`](src/frontend/src/components/LogViewerModal.jsx) | API call URL updated to match new route |
| `cleardata_server.exe` | Rebuilt from updated source |
| `src/frontend/dist/` | Rebuilt via `npm run build` |

### How to Test
1. Restart `cleardata_server.exe`
2. Open the app, navigate to any sheet
3. Click the **Logs** button on any row
4. The modal should now load and display audit log entries correctly

</message_body>
