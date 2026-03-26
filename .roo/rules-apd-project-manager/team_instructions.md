<routing_table>

## Workflow Routing
This table defines the sequence of transitions for the ClearData team.

Message templates are located at `agent_framework/inbox/templates/`.

| Trigger Condition | From (Origin) | To (Destination) | Message Template |
|---|---|---|---|
| Phase Start / Backend Task Ready | apd-project-manager | apd-backend-dev | message_task.md |
| Phase Start / Frontend Task Ready | apd-project-manager | apd-frontend-dev | message_task.md |
| Backend Task Completed | apd-backend-dev | apd-project-manager | message_report.md |
| Frontend Task Completed | apd-frontend-dev | apd-project-manager | message_report.md |
| Review Failed (Backend) | apd-project-manager | apd-backend-dev | message_task.md |
| Review Failed (Frontend) | apd-project-manager | apd-frontend-dev | message_task.md |
| Phase End / Feedback Needed | apd-project-manager | user | message_report.md |
| User Feedback Received | user | apd-project-manager | message_briefing.md |
| Input Needed | [any] | user | message_briefing.md |
| No matching trigger condition found | [any] | user | message_report.md |

</routing_table>
