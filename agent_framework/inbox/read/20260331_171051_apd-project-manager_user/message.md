<message_metadata>
from: apd-project-manager
to: user
subject: Modal layout fixes applied — backdrop, flex-col card, PK header, footer buttons
</message_metadata>

<message_body>

## Completed

All three modal issues are fixed. Build passes with zero errors.

## Changes Applied

### [`src/frontend/src/pages/SheetPage.jsx`](src/frontend/src/pages/SheetPage.jsx)

- **Backdrop:** `fixed inset-0 z-50` → `fixed top-0 left-0 right-0 bottom-0 z-[9999]` — same as `LogViewerModal`
- **Body scroll lock:** `useEffect` now sets `document.body.style.overflow = 'hidden'` when modal opens, restores on close/unmount
- **Card structure:** now `flex flex-col max-h-[90vh]` with three children:
  - Header (`flex-shrink-0`) — title + × button
  - Body (`overflow-y-auto flex-1`) — form fields only
  - Footer (`flex-shrink-0`) — Cancel + Submit buttons
- **Edit header:** shows `Edit — EQUIP. ATIVOS — <span class="text-purple-700">1VY7D73</span>` (PK in purple, same style as Logs modal)
- **Create header:** unchanged — `Create — {sheetName}`

### [`src/frontend/src/components/DynamicForm.jsx`](src/frontend/src/components/DynamicForm.jsx)

- Added `id="dynamic-form"` to the `<form>` element
- Removed the Cancel/Submit button row from inside the form
- Footer Submit button uses `form="dynamic-form"` to trigger validation and submission from outside the scroll container

## How to Test

1. Start the frontend dev server: `cd src/frontend && npm run dev`
2. Open any sheet → click **Edit** on any row
3. Verify: backdrop covers the full screen including the top bar
4. Verify: header shows `Edit — {sheet} — {pk_value}` with the PK in purple
5. Verify: Cancel and Update buttons are pinned at the bottom (footer), not inside the scrollable area
6. Click **+ Add New** and verify the same layout with `Create — {sheet}` header

</message_body>
