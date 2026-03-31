import React, { useEffect, useState } from 'react'
import apiClient from '../api/client'

/**
 * LogViewerModal
 * @param {boolean}  isOpen    - controls visibility
 * @param {Function} onClose   - called when user closes the modal
 * @param {string}   sheetName - sheet name (for API call)
 * @param {string}   pkValue   - PK value (for API call and title)
 */
export default function LogViewerModal({ isOpen, onClose, sheetName, pkValue }) {
  const [logs, setLogs] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  // Issue 1: Lock body scroll when modal is open so the fixed backdrop covers the full viewport
  useEffect(() => {
    if (isOpen) {
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = ''
    }
    return () => {
      document.body.style.overflow = ''
    }
  }, [isOpen])

  useEffect(() => {
    if (!isOpen || !sheetName || pkValue === null || pkValue === undefined) return

    setLoading(true)
    setError(null)
    setLogs([])

    apiClient
      .get(`/sheets/${encodeURIComponent(sheetName)}/logs/${encodeURIComponent(pkValue)}`)
      .then((res) => {
        // Reverse so newest entries appear first
        const entries = Array.isArray(res.data) ? [...res.data].reverse() : []
        setLogs(entries)
      })
      .catch((err) => {
        setError(err.response?.data?.error || 'Failed to load logs.')
      })
      .finally(() => setLoading(false))
  }, [isOpen, sheetName, pkValue])

  if (!isOpen) return null

  const formatTimestamp = (ts) => {
    if (!ts) return '—'
    const d = new Date(ts)
    if (isNaN(d.getTime())) return ts
    const pad = (n) => String(n).padStart(2, '0')
    return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
  }

  const operationBadge = (op) => {
    const upper = (op || '').toUpperCase()
    const styles = {
      CREATE: 'bg-green-100 text-green-700',
      UPDATE: 'bg-blue-100 text-blue-700',
      DELETE: 'bg-red-100 text-red-700',
    }
    const cls = styles[upper] || 'bg-gray-100 text-gray-700'
    return (
      <span className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-semibold uppercase ${cls}`}>
        {upper || op}
      </span>
    )
  }

  const renderKeyValueList = (obj) => {
    if (!obj || typeof obj !== 'object') return null
    const entries = Object.entries(obj)
    if (entries.length === 0) return null
    return (
      <ul className="mt-1 space-y-0.5">
        {entries.map(([k, v]) => (
          <li key={k} className="flex gap-2 text-xs text-gray-700">
            <span className="font-medium text-gray-500 min-w-[120px] shrink-0">{k}:</span>
            <span className="break-all">{v !== null && v !== undefined ? String(v) : '—'}</span>
          </li>
        ))}
      </ul>
    )
  }

  // Issue 4: Detect empty→value transitions and render a "novo" badge instead of red strikethrough
  const isEmpty = (val) => val === null || val === undefined || val === ''

  const renderUpdateDiff = (entry) => {
    const before = entry.before || {}
    const after = entry.after || {}
    const changedKeys = Object.keys(after).filter(
      (k) => String(before[k]) !== String(after[k])
    )

    if (changedKeys.length === 0) {
      return (
        <p className="text-xs text-gray-400 italic mt-1">Nenhuma alteração detectada.</p>
      )
    }

    return (
      <ul className="mt-1 space-y-1">
        {changedKeys.map((k) => {
          const wasEmpty = isEmpty(before[k])
          const afterVal = after[k] !== null && after[k] !== undefined ? String(after[k]) : '—'

          if (wasEmpty) {
            // Empty → value: show "novo" badge + new value only
            return (
              <li key={k} className="text-xs flex items-center gap-1 flex-wrap">
                <span className="font-medium text-gray-600 min-w-[120px] inline-block">{k}:</span>
                <span className="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-semibold bg-green-100 text-green-700 uppercase tracking-wide">
                  novo
                </span>
                <span className="text-green-600 bg-green-50 px-1 rounded">{afterVal}</span>
              </li>
            )
          }

          // Value → value: existing red strikethrough → green behavior
          return (
            <li key={k} className="text-xs">
              <span className="font-medium text-gray-600 min-w-[120px] inline-block">{k}:</span>
              <span className="ml-1 line-through text-red-500 bg-red-50 px-1 rounded">
                {String(before[k])}
              </span>
              <span className="mx-1 text-gray-400">→</span>
              <span className="text-green-600 bg-green-50 px-1 rounded">{afterVal}</span>
            </li>
          )
        })}
      </ul>
    )
  }

  return (
    /* Issue 1: Backdrop — explicit top/left/right/bottom + z-[9999] to guarantee full viewport coverage above all layout elements */
    <div
      className="fixed top-0 left-0 right-0 bottom-0 z-[9999] flex items-center justify-center bg-black bg-opacity-50"
      onClick={(e) => { if (e.target === e.currentTarget) onClose() }}
    >
      {/* Modal card — flex flex-col so header/footer are flex-shrink-0 and body scrolls */}
      <div className="bg-white rounded-2xl shadow-xl w-full max-w-2xl mx-4 flex flex-col max-h-[90vh]">

        {/* Issue 3: Header — flex-shrink-0 */}
        <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100 flex-shrink-0">
          <h2 className="text-lg font-semibold text-gray-800">
            Logs — <span className="text-purple-700">{pkValue}</span>
          </h2>
          <button
            onClick={onClose}
            className="text-gray-400 hover:text-gray-600 text-xl font-bold leading-none"
            aria-label="Close"
          >
            ×
          </button>
        </div>

        {/* Issue 3: Scrollable body — overflow-y-auto flex-1 */}
        <div className="overflow-y-auto flex-1 px-6 py-4">
          {loading && (
            <p className="text-sm text-gray-500 text-center py-8">Loading logs…</p>
          )}

          {!loading && error && (
            <div className="bg-red-50 border border-red-200 rounded-lg px-4 py-3 text-red-600 text-sm">
              {error}
            </div>
          )}

          {!loading && !error && logs.length === 0 && (
            <p className="text-sm text-gray-400 text-center py-8">
              Nenhum log encontrado para este registro.
            </p>
          )}

          {!loading && !error && logs.length > 0 && (
            <ul className="space-y-4">
              {logs.map((entry, idx) => (
                <li
                  key={idx}
                  className="border border-gray-200 rounded-lg p-4 space-y-2"
                >
                  {/* Top row: timestamp + operation + user */}
                  <div className="flex flex-wrap items-center gap-3">
                    <span className="text-xs text-gray-500 font-mono">
                      {formatTimestamp(entry.timestamp)}
                    </span>
                    {operationBadge(entry.operation)}
                    {entry.username && (
                      <span className="text-xs text-gray-600">
                        <span className="font-medium">User:</span> {entry.username}
                      </span>
                    )}
                  </div>

                  {/* UPDATE: show only changed fields */}
                  {(entry.operation || '').toUpperCase() === 'UPDATE' ? (
                    <div>
                      <p className="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-1">Alterações</p>
                      {renderUpdateDiff(entry)}
                    </div>
                  ) : (
                    <>
                      {/* Before */}
                      {entry.before && (
                        <div>
                          <p className="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-1">Before</p>
                          {renderKeyValueList(entry.before)}
                        </div>
                      )}

                      {/* After */}
                      {entry.after && (
                        <div>
                          <p className="text-xs font-semibold text-gray-500 uppercase tracking-wide mb-1">After</p>
                          {renderKeyValueList(entry.after)}
                        </div>
                      )}
                    </>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>

        {/* Issue 2 & 3: Footer — flex-shrink-0, rounded-b-2xl to match card shape */}
        <div className="flex-shrink-0 border-t border-gray-100 rounded-b-2xl px-6 py-3 flex justify-end">
          <button
            onClick={onClose}
            className="text-sm text-gray-500 hover:text-gray-700 font-medium px-4 py-1.5 rounded-lg hover:bg-gray-100 transition-colors"
          >
            Fechar
          </button>
        </div>

      </div>
    </div>
  )
}
