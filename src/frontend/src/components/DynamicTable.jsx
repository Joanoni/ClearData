import React, { useState, useEffect } from 'react'

/**
 * DynamicTable
 * @param {Object[]} columns        - array of column config objects with display_name
 * @param {Object[]} rows           - array of row data objects
 * @param {string}   pkField        - the display_name of the primary key column
 * @param {Function} onEdit         - called with (row)
 * @param {Function} onDelete       - called with (pkValue)
 * @param {Function} onViewLogs     - called with (pkValue); if provided, shows Logs button
 * @param {number}   total          - total record count from backend
 * @param {number}   page           - current 1-based page number
 * @param {number}   pageSize       - records per page
 * @param {Function} onPageChange   - called with (newPage)
 * @param {Object}   filters        - { [display_name]: filterValue }
 * @param {Function} onFilterChange - called with (display_name, value)
 */
export default function DynamicTable({
  columns,
  rows,
  pkField,
  onEdit,
  onDelete,
  onViewLogs,
  total = 0,
  page = 1,
  pageSize = 20,
  onPageChange,
  filters = {},
  onFilterChange,
  loading = false,
}) {
  // Local draft state — holds in-progress filter values while the user types.
  // Initialised from the `filters` prop; synced back when `filters` changes externally.
  const [filterDraft, setFilterDraft] = useState(() => ({ ...filters }))

  useEffect(() => {
    setFilterDraft({ ...filters })
  }, [filters])

  if (!columns || columns.length === 0) {
    return <p className="text-gray-500 text-sm">No columns configured.</p>
  }

  const hasActions = Boolean(onEdit || onDelete || onViewLogs)
  const totalPages = total > 0 ? Math.ceil(total / pageSize) : 1
  const hasActiveFilters = Object.values(filters).some((v) => v && v.trim() !== '')

  // Record range display
  const rangeStart = total === 0 ? 0 : (page - 1) * pageSize + 1
  const rangeEnd = Math.min(page * pageSize, total)

  return (
    <div className="flex flex-col h-full">
      {/* Scrollable table area */}
      <div
        className="overflow-auto flex-1 rounded-lg border border-gray-200 relative"
        style={{ maxHeight: 'calc(100vh - 280px)' }}
      >
        {/* Loading overlay — sits on top of existing rows without unmounting the table */}
        {loading && (
          <div className="absolute inset-0 z-20 bg-white bg-opacity-60 flex items-center justify-center pointer-events-none">
            <span className="text-sm text-gray-500 font-medium">Loading…</span>
          </div>
        )}
        <table className="min-w-full divide-y divide-gray-200 text-sm">
          <thead className="bg-gray-50 sticky top-0 z-10">
            {/* Row 1: Column names */}
              <tr>
                {hasActions && (
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-600 uppercase tracking-wider bg-gray-50">
                    Actions
                  </th>
                )}
                {columns.map((col) => (
                  <th
                    key={col.display_name}
                    className="px-4 py-3 text-left text-xs font-semibold text-gray-600 uppercase tracking-wider bg-gray-50"
                  >
                    {col.display_name}
                  </th>
                ))}
              </tr>
              {/* Row 2: Filter inputs */}
              <tr className="bg-gray-50 border-t border-gray-200">
                {hasActions && (
                  <th className="px-2 py-1 bg-gray-50" />
                )}
                {columns.map((col) => (
                  <th key={col.display_name} className="px-2 py-1 bg-gray-50">
                    <input
                      type="text"
                      placeholder="Filter..."
                      value={filterDraft[col.display_name] ?? ''}
                      onChange={(e) =>
                        setFilterDraft((prev) => ({
                          ...prev,
                          [col.display_name]: e.target.value,
                        }))
                      }
                      onBlur={() =>
                        onFilterChange &&
                        onFilterChange(col.display_name, filterDraft[col.display_name] ?? '')
                      }
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                          onFilterChange &&
                            onFilterChange(col.display_name, filterDraft[col.display_name] ?? '')
                        }
                      }}
                      className="w-full px-2 py-1 text-xs border border-gray-300 rounded focus:outline-none focus:ring-1 focus:ring-blue-400 bg-white font-normal"
                    />
                  </th>
                ))}
              </tr>
          </thead>
          <tbody className="bg-white divide-y divide-gray-100">
            {rows && rows.length > 0 ? (
              rows.map((row, idx) => {
                const pkValue = pkField ? row[pkField] : null
                return (
                  <tr key={idx} className="hover:bg-gray-50 transition-colors">
                    {hasActions && (
                      <td className="px-4 py-3 text-left space-x-2 whitespace-nowrap">
                        {onViewLogs && (
                          <button
                            onClick={() => onViewLogs(pkValue)}
                            className="inline-flex items-center px-3 py-1 rounded-md text-xs font-medium bg-purple-50 text-purple-700 hover:bg-purple-100 transition-colors"
                          >
                            Logs
                          </button>
                        )}
                        {onEdit && (
                          <button
                            onClick={() => onEdit(row)}
                            className="inline-flex items-center px-3 py-1 rounded-md text-xs font-medium bg-blue-50 text-blue-700 hover:bg-blue-100 transition-colors"
                          >
                            Edit
                          </button>
                        )}
                        {onDelete && (
                          <button
                            onClick={() => onDelete(pkValue)}
                            className="inline-flex items-center px-3 py-1 rounded-md text-xs font-medium bg-red-50 text-red-700 hover:bg-red-100 transition-colors"
                          >
                            Delete
                          </button>
                        )}
                      </td>
                    )}
                    {columns.map((col) => (
                      <td
                        key={col.display_name}
                        className="px-4 py-3 text-gray-800 whitespace-nowrap"
                      >
                        {row[col.display_name] !== undefined && row[col.display_name] !== null
                          ? String(row[col.display_name])
                          : '—'}
                      </td>
                    ))}
                  </tr>
                )
              })
            ) : (
              <tr>
                <td
                  colSpan={columns.length + (hasActions ? 1 : 0)}
                  className="px-4 py-6 text-center text-gray-400"
                >
                  {hasActiveFilters
                    ? 'No records match the current filters.'
                    : 'No records found.'}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Pagination bar — outside the scroll area */}
      <div className="flex items-center justify-between px-2 py-3 text-sm text-gray-600 flex-shrink-0">
        {/* Left: record count */}
        <span>
          {total === 0
            ? 'No records'
            : `Showing ${rangeStart}–${rangeEnd} of ${total} records`}
        </span>

        {/* Right: page controls */}
        <div className="flex items-center gap-3">
          <button
            onClick={() => onPageChange && onPageChange(page - 1)}
            disabled={page <= 1}
            className="px-3 py-1 rounded-md border border-gray-300 text-xs font-medium disabled:opacity-40 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            ← Prev
          </button>
          <span className="text-xs font-medium">
            Page {page} of {totalPages}
          </span>
          <button
            onClick={() => onPageChange && onPageChange(page + 1)}
            disabled={page >= totalPages}
            className="px-3 py-1 rounded-md border border-gray-300 text-xs font-medium disabled:opacity-40 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            Next →
          </button>
        </div>
      </div>
    </div>
  )
}
