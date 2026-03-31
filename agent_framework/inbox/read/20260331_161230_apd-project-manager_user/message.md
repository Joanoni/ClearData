<message_metadata>
from: apd-project-manager
to: user
subject: Fix Complete — Table stays mounted during filter/pagination fetches
</message_metadata>

<message_body>

## Fix Delivered

**Root cause:** [`SheetPage.jsx`](src/frontend/src/pages/SheetPage.jsx) used a ternary — when `rowsLoading` was `true`, `DynamicTable` was fully unmounted and replaced with a spinner div. Every filter/page change caused the table to disappear and remount.

## Changes Made

| File | Change |
|---|---|
| [`src/frontend/src/pages/SheetPage.jsx`](src/frontend/src/pages/SheetPage.jsx) | Removed the ternary. `DynamicTable` is now always rendered; `loading={rowsLoading}` is passed as a prop. |
| [`src/frontend/src/components/DynamicTable.jsx`](src/frontend/src/components/DynamicTable.jsx) | Added `loading` prop. When `true`, an absolutely-positioned semi-transparent overlay with "Loading…" text appears over the existing table rows — the table structure stays mounted and visible throughout the fetch. |

Frontend rebuilt (`vite build` — exit 0). Restart the server to serve the new `dist/` assets.

</message_body>
