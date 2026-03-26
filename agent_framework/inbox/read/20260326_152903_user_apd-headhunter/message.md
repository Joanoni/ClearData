<message_metadata>
from: user
to: apd-headhunter
subject: New Project Briefing
</message_metadata>

<message_body>

# Project Briefing: ClearData

## 1. Executive Summary

ClearData is a metadata-driven middleware designed to provide a web interface for managing Excel spreadsheet data. The primary goal is to prevent direct manual editing of `.xlsx` files, ensuring data integrity through a controlled UI, concurrency management, and a robust audit/backup system. The application adapts its structure dynamically based on a central configuration file.

## 2. Technical Stack

* **Backend:** Golang with **Gin Gonic** framework.
* **Excel Engine:** `github.com/xuri/excelize/v2`.
* **Frontend:** React with Tailwind CSS (Dynamic Form/List Generation).
* **Storage:** File-system based (Excel + JSON Logs/Backups). **No SQL Database for V1.**
* **Auth:** Plain-text credentials file (`login.txt`) stored in the system folder.

## 3. Runtime Directory Structure

*Instruction for Agents: The system must operate within and manage this specific hierarchy. Agents MUST create these folders and provide sample files for user testing.*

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

## 4. Configuration Schema (JSON Specification)

*The system must use the following JSON structure to define its behavior. All logic in Backend and Frontend must be derived from this configuration.*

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

## 5. Agent Roster (Team Definition)

### A. project-manager (agent_1)

* **Role:** Lead Architect & Orchestrator.
* **Responsibilities:** - Decompose the project into tasks based on the 4 defined phases.
  - Perform code reviews focusing on the dynamic nature of the engine and Go Mutex implementation.
  - Ensure the **Primary Key (`is_primary_key`)** conflict check is implemented correctly.
  - Orchestrate the creation of test data files for user validation.

### B. backend-dev (agent_2)

* **Role:** Golang/Gin Engineer.
* **Responsibilities:** - Implement the Dynamic Config Parser and Excel Repository.
  - Create the Backup rotation and Logging systems.
  - **Test Assets:** Generate a sample `planilha_alvo.xlsx` and a valid `config.json` for testing.

### C. frontend-dev (agent_3)

* **Role:** React/Frontend Engineer.
* **Responsibilities:** - Build the dynamic UI engine (Sidebar, Home, Lists, Forms).
  - Implement dynamic form validation.
  - Ensure the Home dashboard correctly aggregates ALL sheets as per Section 7.

## 6. Workflow & Routing Table

| Trigger Condition | From (Origin) | To (Destination) | Description |
| :--- | :--- | :--- | :--- |
| Phase Start / Backend Task Ready | project-manager | backend-dev | PM assigns Go/Gin, Config, or File IO task. |
| Phase Start / Frontend Task Ready | project-manager | frontend-dev | PM assigns React UI or Dynamic Form task. |
| Backend Task Completed | backend-dev | project-manager | Backend dev submits work for code review. |
| Frontend Task Completed | frontend-dev | project-manager | Frontend dev submits work for code review. |
| Review Failed (Backend) | project-manager | backend-dev | Fixes required in Go logic or concurrency handling. |
| Review Failed (Frontend) | project-manager | frontend-dev | Fixes required in React components or integration. |
| Phase End / Feedback Needed | project-manager | user | PM reports progress and provides testing instructions. |
| User Feedback Received | user | project-manager | User provides feedback to continue or adjust. |

## 7. Phase-Based Roadmap

### Phase 1: Foundation & Test Assets
* Setup project structure following Section 3.
* Implement the Config Parser for the JSON Schema in Section 4.
* **Test Asset Creation:** Agents must create a sample `login.txt` and an initial `planilha_alvo.xlsx` with dummy data.
* **Deliverable:** Backend can read config and authenticate against `login.txt`.

### Phase 2: The "ClearData" Engine (Backend Logic)
* Implement Excel CRUD with **Concurrency Control** and **PK Conflict Validation**.
* Implement Logging and Backup rotation logic.
* **Deliverable:** REST API for CRUD with full audit trails. User can test via Postman/Curl using the sample assets.

### Phase 3: Dynamic Web UI & Home Dashboard
* **Sidebar:** List all sheets from config.
* **Home Dashboard:** Must display **ALL** configured sheets. For each sheet, list the latest items (count defined by `recent_items_count`) based on `index_logs.json`.
* **Dynamic Views:** Table listing (respecting `show_in_list`) and Dynamic Forms.
* **Deliverable:** UI that adapts to any Excel configuration.

### Phase 4: Integration & Polish
* Connect Frontend with Backend API.
* Refine error handling and final deployment assets.
* **Deliverable:** Complete ClearData system ready for production use.

## 8. Development Constraints
* **Testability:** Agents MUST generate necessary files (Excel samples, index JSONs, etc.) so the user can perform tests at any stage.
* **Concurrency:** Mandatory use of `sync.Mutex` in Go for all Excel operations.
* **Dynamic Schema:** Hardcoding sheet or column names is strictly forbidden.
* **Primary Key:** Must be user-provided and validated for uniqueness in the Backend.
* **No Tests:** Focus on implementation and PM manual review.

</message_body>
