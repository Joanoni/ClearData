<message_metadata>
from: apd-project-manager
to: user
subject: AI chat 404 resolved — stale binary rebuilt
</message_metadata>

<message_body>

## Root Cause

The code was correct. The 404 was caused by a **stale binary**: `cleardata_server.exe` was compiled before the AI routes were added to [`main.go`](src/backend/main.go). The running process did not know about `POST /api/ai/chat`.

**Evidence:**
- [`vite.config.js`](src/frontend/vite.config.js) — proxy `/api` → `http://localhost:8080` ✅
- [`main.go`](src/backend/main.go) — `protected.POST("/ai/chat", aiHandler.Chat)` ✅
- [`ai.js`](src/frontend/src/api/ai.js) — `client.post('/ai/chat', ...)` (no double prefix) ✅
- Direct test to port 8080 confirmed 404 from the old binary, not from Vite

## Fix Applied

1. Killed stale process
2. Rebuilt: `cd src/backend && go build -o ../../cleardata_server.exe .`
3. Started new binary — Gin startup log confirms `POST /api/ai/chat` is registered
4. Verified: direct `POST http://localhost:8080/api/ai/chat` now returns `401 {"error":"authorization header missing"}` — correct JWT-protected response

## How to Test

1. Open `http://localhost:5173` in the browser
2. Log in with your credentials
3. Navigate to the AI page
4. Send a chat message — it should reach the backend and return a Claude response

## Lesson Recorded

Added to [`agent_framework/memory/lessons_learned.md`](agent_framework/memory/lessons_learned.md): after any backend source change, always rebuild the binary and restart the process before diagnosing route-level 404s.

</message_body>
