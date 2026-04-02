<message_metadata>
from: apd-project-manager
to: user
subject: Phase 14 Complete — Sidebar Active User Display
</message_metadata>

<message_body>

## Phase 14 Complete ✅

### What was done

Two frontend files were modified — no backend changes required.

**[`AuthContext.jsx`](src/frontend/src/context/AuthContext.jsx)**
- Added `decodeJwtUsername()` helper that decodes the JWT `sub` claim client-side using `atob` (no new packages).
- `username` is derived via `useMemo` and exposed in the auth context alongside the existing fields.

**[`Sidebar.jsx`](src/frontend/src/components/Sidebar.jsx)**
- The header block now shows **"ClearData"** on line 1 and **"👤 {username}"** on line 2 (muted `text-gray-400 text-xs`), rendered only when a username is available.
- Nav top padding increased from `py-4` → `pt-6 pb-4` so the Home and sheet links sit slightly lower.

### How to test
1. Rebuild the frontend: `cd src/frontend && npm run build`
2. Restart `cleardata_server.exe`
3. Log in — the sidebar should show your username below "ClearData" and the nav links should start a bit lower.

</message_body>
