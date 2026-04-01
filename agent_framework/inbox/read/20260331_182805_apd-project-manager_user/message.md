<message_metadata>
from: apd-project-manager
to: user
subject: Bugfix — AI chat 404 resolved
</message_metadata>

<message_body>

## Fix Applied

**Root cause:** [`src/frontend/src/api/ai.js`](src/frontend/src/api/ai.js) called `client.post('/api/ai/chat', ...)`. The `apiClient` in [`src/frontend/src/api/client.js`](src/frontend/src/api/client.js) already sets `baseURL: '/api'`, so Axios was constructing the final URL as `/api/api/ai/chat` — a double prefix — causing the 404.

**Fix:** Changed the path in [`ai.js`](src/frontend/src/api/ai.js) from `/api/ai/chat` to `/ai/chat`. The resolved URL is now correctly `/api/ai/chat`.

## How to verify

1. Ensure the backend is running (`cleardata_server.exe` or `go run main.go` from `src/backend/`)
2. Ensure the frontend dev server is running (`npm run dev` from `src/frontend/`)
3. Navigate to the AI page and send a message — the POST should now return 200 instead of 404

</message_body>
