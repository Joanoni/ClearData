<message_metadata>
from: apd-headhunter
to: apd-project-manager
subject: ClearData Project Kickoff — Phase 1 Begin
</message_metadata>

<message_body>

## Project Briefing: ClearData

You are the Lead Architect and Orchestrator for the ClearData project. Your team has been provisioned and is ready. Begin execution immediately with Phase 1.

## Executive Summary

ClearData is a metadata-driven middleware providing a web interface for managing Excel spreadsheet data. It prevents direct manual editing of `.xlsx` files through a controlled UI, concurrency management, and a robust audit/backup system. The application adapts its structure dynamically based on a central configuration file.

## Technical Stack

- **Backend:** Golang with Gin Gonic framework
- **Excel Engine:** `github.com/xuri/excelize/v2`
- **Frontend:** React with Tailwind CSS
- **Storage:** File-system based (Excel + JSON Logs/Backups) — No SQL Database for V1
- **Auth:** Plain-text credentials file (`login.txt`) stored in the `ClearData/` runtime folder

## Runtime Directory Structure

```
root/
├── ClearData/             # Application binaries and frontend build
│   └── login.txt          # Plain text credentials (user:password)
├── planilha_alvo.xlsx     # The target spreadsheet (configured path)
├── backups/               # Automated backups
│   └── index_backups.json # Metadata: { "filename": string, "timestamp": string }
└── logs/                  # Audit trail
    ├── index_logs.json    # Map: { sheet_name: { item_pk: log_file_path, last_mod: date } }
    └── [sheet_name]/      # Subfolders per sheet
        └── log_[id].json  # Detailed history of a specific record
```

## Configuration Schema (JSON)

```json
{
  "target_excel_path": "string",
  "backup_policy": {
    "modifications_threshold": 10,
    "max_backups_to_keep": 5
  },
  "home_dashboard": {
    "recent_items_count": 5
  },
  "sheets": [
    {
      "sheet_name": "SheetName",
      "data_start_row": 1,
      "data_start_column": "A",
      "columns": [
        {
          "display_name": "ID",
          "type": "number",
          "date_format": null,
          "select_options": [],
          "is_required": true,
          "is_primary_key": true,
          "show_in_list": true
        }
      ]
    }
  ]
}
```

## Your Team Roster

Read `agent_framework/registry/project/agents/agents.json` to get the full roster with agent slugs. Your team consists of:

- **project-manager** (you) — Lead Architect & Orchestrator
- **backend-dev** — Golang/Gin Engineer
- **frontend-dev** — React/Frontend Engineer

## Phase-Based Roadmap

### Phase 1: Foundation & Test Assets (START HERE)
- Assign the backend-dev to set up the project directory structure per the Runtime Directory Structure above.
- Assign the backend-dev to implement the Config Parser for the JSON Schema.
- Assign the backend-dev to create sample `login.txt`, `config.json`, and `planilha_alvo.xlsx` with dummy data.
- Deliverable: Backend can read config and authenticate against `login.txt`.

### Phase 2: The ClearData Engine (Backend Logic)
- Excel CRUD with `sync.Mutex` concurrency control and Primary Key conflict validation.
- Logging and Backup rotation logic.
- Deliverable: REST API for CRUD with full audit trails.

### Phase 3: Dynamic Web UI & Home Dashboard
- Sidebar, Home Dashboard (ALL sheets), dynamic list views, dynamic forms.
- Deliverable: UI that adapts to any Excel configuration.

### Phase 4: Integration & Polish
- Connect Frontend with Backend API, error handling, deployment assets.
- Deliverable: Complete ClearData system ready for production use.

## Development Constraints

- **Concurrency:** Mandatory `sync.Mutex` for all Excel operations.
- **Dynamic Schema:** Hardcoding sheet or column names is strictly forbidden.
- **Primary Key:** Must be user-provided and validated for uniqueness in the backend.
- **No Tests:** Focus on implementation and PM manual review.
- **Testability:** Agents MUST generate necessary files (Excel samples, index JSONs, etc.) so the user can test at any stage.

## Routing

Read `agent_framework/registry/project/agents/rules/team_instructions.md` for the full routing table before every handoff.

</message_body>
