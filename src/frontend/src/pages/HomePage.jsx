import React, { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import apiClient from '../api/client'
import { useConfig } from '../context/ConfigContext'

export default function HomePage() {
  const { config } = useConfig()
  const [dashboard, setDashboard] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    document.title = 'ClearData — Dashboard'
  }, [])

  useEffect(() => {
    setLoading(true)
    setError(null)
    apiClient.get('/dashboard')
      .then((res) => setDashboard(res.data))
      .catch((err) => setError(err.response?.data?.error || 'Failed to load dashboard'))
      .finally(() => setLoading(false))
  }, [])

  // Build a map of sheet_name -> show_in_list column display_names from config
  const getListColumns = (sheetName) => {
    if (!config?.sheets) return null
    const sheet = config.sheets.find((s) => s.sheet_name === sheetName)
    if (!sheet) return null
    return sheet.columns.filter((c) => c.show_in_list)
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <p className="text-gray-500">Loading dashboard...</p>
      </div>
    )
  }

  if (error) {
    return (
      <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-red-600">
        {error}
      </div>
    )
  }

  const sheets = dashboard?.sheets || []

  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-bold text-gray-800">Dashboard</h1>

      {sheets.length === 0 && (
        <p className="text-gray-500">No sheets available.</p>
      )}

      {sheets.map((sheetData) => {
        const listColumns = getListColumns(sheetData.sheet_name)
        const recentItems = sheetData.recent_items || []

        // Derive columns from config show_in_list, or fall back to keys of first item
        let displayColumns
        if (listColumns && listColumns.length > 0) {
          displayColumns = listColumns.map((c) => c.display_name)
        } else if (recentItems.length > 0) {
          displayColumns = Object.keys(recentItems[0])
        } else {
          displayColumns = []
        }

        return (
          <section key={sheetData.sheet_name} className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">
            <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100">
              <h2 className="text-lg font-semibold text-gray-800">{sheetData.sheet_name}</h2>
              <Link
                to={`/sheets/${encodeURIComponent(sheetData.sheet_name)}`}
                className="text-sm text-blue-600 hover:text-blue-800 font-medium"
              >
                View All →
              </Link>
            </div>

            {recentItems.length === 0 ? (
              <p className="px-6 py-4 text-gray-400 text-sm">No recent items.</p>
            ) : (
              <div className="overflow-x-auto">
                <table className="min-w-full divide-y divide-gray-100 text-sm">
                  <thead className="bg-gray-50">
                    <tr>
                      {displayColumns.map((colName) => (
                        <th
                          key={colName}
                          className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider"
                        >
                          {colName}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-gray-50">
                    {recentItems.map((item, idx) => (
                      <tr key={idx} className="hover:bg-gray-50 transition-colors">
                        {displayColumns.map((colName) => (
                          <td key={colName} className="px-4 py-3 text-gray-700 whitespace-nowrap">
                            {item[colName] !== undefined && item[colName] !== null
                              ? String(item[colName])
                              : '—'}
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        )
      })}
    </div>
  )
}
