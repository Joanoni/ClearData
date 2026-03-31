<message_metadata>
from: apd-project-manager
to: user
subject: Enhancement Complete — Filter now triggers on blur/Enter
</message_metadata>

<message_body>

## Enhancement Delivered

[`src/frontend/src/components/DynamicTable.jsx`](src/frontend/src/components/DynamicTable.jsx) has been updated.

## What Changed

- Filter inputs no longer fire on every keystroke.
- `onFilterChange` (which triggers the backend API call) is now called only when:
  - The input **loses focus** (`onBlur`), or
  - The user presses **Enter** (`onKeyDown`).
- Typed text remains visible in the input while typing (local draft state).
- Switching sheets resets the filter inputs correctly.

## How to Test

1. Start the frontend dev server: `cd src/frontend && npm run dev`
2. Open any sheet table.
3. Type in a filter column — no API call fires while typing.
4. Click away from the input (or press Enter) — the filter applies and the table updates.

Build verified: `npm run build` exits with code 0.

</message_body>
