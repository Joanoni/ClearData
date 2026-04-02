import React from 'react'

/**
 * ChatTable — read-only inline table for AI chat responses.
 * @param {{ columns: string[], rows: object[] }} table
 */
export default function ChatTable({ table }) {
  if (!table || !table.columns || table.columns.length === 0) return null
  const { columns, rows } = table

  return (
    <div className="overflow-auto rounded-lg border border-gray-200 shadow-sm" style={{ maxHeight: '300px' }}>
      <table className="min-w-full divide-y divide-gray-200 text-xs">
        <thead className="bg-gray-50 sticky top-0 z-10">
          <tr>
            {columns.map(col => (
              <th
                key={col}
                className="px-3 py-2 text-left text-xs font-semibold text-gray-600 uppercase tracking-wider whitespace-nowrap"
              >
                {col}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="bg-white divide-y divide-gray-100">
          {rows && rows.length > 0 ? (
            rows.map((row, idx) => (
              <tr key={idx} className="hover:bg-gray-50 transition-colors">
                {columns.map(col => (
                  <td key={col} className="px-3 py-2 text-gray-800 whitespace-nowrap">
                    {row[col] !== undefined && row[col] !== null ? String(row[col]) : '—'}
                  </td>
                ))}
              </tr>
            ))
          ) : (
            <tr>
              <td colSpan={columns.length} className="px-3 py-4 text-center text-gray-400">
                No results.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}
