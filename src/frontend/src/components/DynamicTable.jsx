import React from 'react'

/**
 * DynamicTable
 * @param {Object[]} columns - array of column config objects with display_name
 * @param {Object[]} rows    - array of row data objects
 * @param {string}   pkField - the display_name of the primary key column
 * @param {Function} onEdit   - called with (row)
 * @param {Function} onDelete - called with (pkValue)
 */
export default function DynamicTable({ columns, rows, pkField, onEdit, onDelete }) {
  if (!columns || columns.length === 0) {
    return <p className="text-gray-500 text-sm">No columns configured.</p>
  }

  return (
    <div className="overflow-x-auto rounded-lg border border-gray-200">
      <table className="min-w-full divide-y divide-gray-200 text-sm">
        <thead className="bg-gray-50">
          <tr>
            {columns.map((col) => (
              <th
                key={col.display_name}
                className="px-4 py-3 text-left text-xs font-semibold text-gray-600 uppercase tracking-wider"
              >
                {col.display_name}
              </th>
            ))}
            {(onEdit || onDelete) && (
              <th className="px-4 py-3 text-right text-xs font-semibold text-gray-600 uppercase tracking-wider">
                Actions
              </th>
            )}
          </tr>
        </thead>
        <tbody className="bg-white divide-y divide-gray-100">
          {rows && rows.length > 0 ? (
            rows.map((row, idx) => {
              const pkValue = pkField ? row[pkField] : null
              return (
                <tr key={idx} className="hover:bg-gray-50 transition-colors">
                  {columns.map((col) => (
                    <td key={col.display_name} className="px-4 py-3 text-gray-800 whitespace-nowrap">
                      {row[col.display_name] !== undefined && row[col.display_name] !== null
                        ? String(row[col.display_name])
                        : '—'}
                    </td>
                  ))}
                  {(onEdit || onDelete) && (
                    <td className="px-4 py-3 text-right space-x-2 whitespace-nowrap">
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
                </tr>
              )
            })
          ) : (
            <tr>
              <td
                colSpan={columns.length + (onEdit || onDelete ? 1 : 0)}
                className="px-4 py-6 text-center text-gray-400"
              >
                No records found.
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  )
}
