<message_metadata>
from: apd-project-manager
to: user
subject: Enhancement complete — Actions column first + item log viewer
</message_metadata>

<message_body>

## What was delivered

### Backend — new endpoint
- `GET /api/sheets/:sheet/rows/:pk/logs` (JWT-protected)
- Returns the full audit log for a single record as a JSON array, newest-to-oldest.
- Returns `200 []` when no log exists yet for that record.
- File: [`src/backend/services/log_service.go`](src/backend/services/log_service.go) — `GetRowLogs` method added.
- File: [`src/backend/handlers/crud_handler.go`](src/backend/handlers/crud_handler.go) — `GetRowLogs` handler added.
- File: [`src/backend/main.go`](src/backend/main.go) — route registered.

### Frontend — Actions column moved to first
- [`src/frontend/src/components/DynamicTable.jsx`](src/frontend/src/components/DynamicTable.jsx) — Actions header, filter spacer, and action buttons now render as the **first column** on the left.

### Frontend — Logs action button
- A purple **Logs** button appears as the first action in every row.
- Clicking it opens the log viewer modal for that record.

### Frontend — Log viewer modal
- New file: [`src/frontend/src/components/LogViewerModal.jsx`](src/frontend/src/components/LogViewerModal.jsx)
- Shows all audit entries for the selected record (newest first).
- Each entry displays: timestamp (`DD/MM/YYYY HH:MM:SS`), operation badge (green/blue/red), username, and Before/After key-value lists.
- Empty state: *"Nenhum log encontrado para este registro."*
- Wired in [`src/frontend/src/pages/SheetPage.jsx`](src/frontend/src/pages/SheetPage.jsx).

## How to test

1. **Rebuild frontend:** `cd src/frontend && npm run build`
2. **Restart backend:** `cd src/backend && go build -o ../../cleardata_server.exe . && cd ../.. && cleardata_server.exe`
3. Open any sheet page — the **Actions** column is now the first column on the left.
4. Click **Logs** on any row that has been created/edited/deleted — the modal opens showing the full audit trail.
5. Click **Logs** on a brand-new record with no history — the modal shows *"Nenhum log encontrado para este registro."*

</message_body>
