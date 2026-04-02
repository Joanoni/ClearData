<message_metadata>
from: apd-project-manager
to: user
subject: Phase 12 Complete — AI token overflow fixed
</message_metadata>

<message_body>

## Phase 12 Complete — AI Token Overflow Fix

### Problem
The Anthropic API was returning HTTP 400 `prompt is too long: 214043 tokens > 200000 maximum` because [`buildSystemPrompt()`](src/backend/handlers/ai_handler.go:126) was embedding the entire `AppConfig` JSON as a static payload on every request. For large configs (many sheets + columns), this alone exceeded the token limit before any conversation history was added.

### What Was Changed

**File:** [`src/backend/handlers/ai_handler.go`](src/backend/handlers/ai_handler.go)

| Change | Before | After |
|---|---|---|
| `buildSystemPrompt()` | Serialized full `AppConfig` JSON into prompt | Static role description only — no data payload |
| `buildTools()` | 3 tools: `list_rows`, `get_row`, `global_search` | 4 tools: added `get_config` as the first tool |
| `executeTool()` | No `get_config` case | Handles `get_config`: marshals `h.cfg` to JSON and returns it as tool result |

### How It Works Now
The AI receives a lean system prompt (~100 tokens). When it needs to know what sheets/columns exist, it calls `get_config` as its first tool use — fetching the schema on demand rather than receiving it as a static token payload. All other tools (`list_rows`, `get_row`, `global_search`) work unchanged.

### How to Test
1. Open the AI chat page in the browser
2. Ask: **"Quais planilhas estão disponíveis?"** or **"Liste todos os itens da planilha X"**
3. The AI should now respond without the 400 error — it will call `get_config` first, then use the appropriate data tool

The server binary has been rebuilt and is running.

</message_body>
