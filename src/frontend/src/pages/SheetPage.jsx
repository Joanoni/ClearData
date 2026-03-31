import React, { useState, useEffect, useCallback, useRef } from 'react'
import { useParams } from 'react-router-dom'
import apiClient from '../api/client'
import { useConfig } from '../context/ConfigContext'
import DynamicTable from '../components/DynamicTable'
import DynamicForm from '../components/DynamicForm'
import LogViewerModal from '../components/LogViewerModal'

const PAGE_SIZE = 20

export default function SheetPage() {
  const { sheetName } = useParams()
  const { config } = useConfig()
  const decodedSheet = decodeURIComponent(sheetName)

  const [rows, setRows] = useState([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({})
  const [rowsLoading, setRowsLoading] = useState(true)
  const [rowsError, setRowsError] = useState(null)

  // Edit/Create modal state
  const [modalOpen, setModalOpen] = useState(false)
  const [editRow, setEditRow] = useState(null) // null = create mode
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState(null)

  // Log viewer modal state
  const [logModal, setLogModal] = useState({ open: false, pkValue: null })

  // Toast notification state
  const [toast, setToast] = useState(null) // { message, type }
  const toastTimerRef = useRef(null)

  // Debounce ref for filter changes
  const filterDebounceRef = useRef(null)

  // Derive sheet config from context
  const sheetConfig = config?.sheets?.find(
    (s) => s.sheet_name === decodedSheet
  )

  const allColumns = sheetConfig?.columns || []
  const listColumns = allColumns.filter((c) => c.show_in_list)
  const pkColumn = allColumns.find((c) => c.is_primary_key)
  const pkField = pkColumn?.display_name || null

  // Update page title dynamically
  useEffect(() => {
    document.title = `ClearData — ${decodedSheet}`
  }, [decodedSheet])

  // Lock body scroll when modal is open (same pattern as LogViewerModal)
  useEffect(() => {
    if (modalOpen) {
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = ''
    }
    return () => {
      document.body.style.overflow = ''
    }
  }, [modalOpen])

  // Auto-dismiss toast after 3 seconds
  const showToast = useCallback((message) => {
    if (toastTimerRef.current) clearTimeout(toastTimerRef.current)
    setToast(message)
    toastTimerRef.current = setTimeout(() => setToast(null), 3000)
  }, [])

  // Cleanup timers on unmount
  useEffect(() => {
    return () => {
      if (toastTimerRef.current) clearTimeout(toastTimerRef.current)
      if (filterDebounceRef.current) clearTimeout(filterDebounceRef.current)
    }
  }, [])

  const fetchRows = useCallback((currentPage, currentFilters) => {
    setRowsLoading(true)
    setRowsError(null)
    const params = { page: currentPage, page_size: PAGE_SIZE }
    const activeFilters = Object.fromEntries(
      Object.entries(currentFilters).filter(([, v]) => v.trim() !== '')
    )
    if (Object.keys(activeFilters).length > 0) {
      params.filters = JSON.stringify(activeFilters)
    }
    apiClient
      .get(`/sheets/${encodeURIComponent(decodedSheet)}/rows`, { params })
      .then((res) => {
        setRows(res.data.rows ?? [])
        setTotal(res.data.total ?? 0)
      })
      .catch((err) => setRowsError(err.response?.data?.error || 'Failed to load rows'))
      .finally(() => setRowsLoading(false))
  }, [decodedSheet])

  // On mount / sheet change: reset state and fetch page 1 with no filters
  useEffect(() => {
    setPage(1)
    setFilters({})
    fetchRows(1, {})
  }, [fetchRows])

  // When page changes (user clicks pagination): fetch new page with current filters
  // (skip on initial mount since the above effect handles it)
  const isFirstRender = useRef(true)
  useEffect(() => {
    if (isFirstRender.current) {
      isFirstRender.current = false
      return
    }
    fetchRows(page, filters)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page])

  const handleFilterChange = useCallback((col, val) => {
    setFilters((prev) => {
      const next = { ...prev, [col]: val }
      // Debounce: reset page to 1 and fetch after 300ms
      if (filterDebounceRef.current) clearTimeout(filterDebounceRef.current)
      filterDebounceRef.current = setTimeout(() => {
        setPage(1)
        fetchRows(1, next)
      }, 300)
      return next
    })
  }, [fetchRows])

  const openCreate = () => {
    setEditRow(null)
    setSubmitError(null)
    setModalOpen(true)
  }

  const openEdit = (row) => {
    setEditRow(row)
    setSubmitError(null)
    setModalOpen(true)
  }

  const closeModal = () => {
    setModalOpen(false)
    setEditRow(null)
    setSubmitError(null)
  }

  const handleSubmit = async (formData) => {
    setSubmitting(true)
    setSubmitError(null)
    try {
      if (editRow) {
        // Edit mode: PUT /api/sheets/:sheet/rows/:pk
        const pkValue = editRow[pkField]
        await apiClient.put(
          `/sheets/${encodeURIComponent(decodedSheet)}/rows/${encodeURIComponent(pkValue)}`,
          formData
        )
        closeModal()
        fetchRows(page, filters)
        showToast('Row updated successfully.')
      } else {
        // Create mode: POST /api/sheets/:sheet/rows
        await apiClient.post(
          `/sheets/${encodeURIComponent(decodedSheet)}/rows`,
          formData
        )
        closeModal()
        fetchRows(page, filters)
        showToast('Row created successfully.')
      }
    } catch (err) {
      setSubmitError(err.response?.data?.error || 'Failed to save record')
    } finally {
      setSubmitting(false)
    }
  }

  const handleDelete = async (pkValue) => {
    if (!window.confirm(`Delete record "${pkValue}"? This cannot be undone.`)) return
    try {
      await apiClient.delete(
        `/sheets/${encodeURIComponent(decodedSheet)}/rows/${encodeURIComponent(pkValue)}`
      )
      fetchRows(page, filters)
      showToast('Row deleted successfully.')
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to delete record')
    }
  }

  return (
    <div className="flex flex-col h-full space-y-4">
      {/* Toast notification */}
      {toast && (
        <div className="fixed top-4 right-4 z-50 bg-green-600 text-white text-sm font-medium px-5 py-3 rounded-lg shadow-lg transition-opacity">
          {toast}
        </div>
      )}

      {/* Header */}
      <div className="flex items-center justify-between flex-shrink-0">
        <h1 className="text-2xl font-bold text-gray-800">
          {decodedSheet}
        </h1>
        <button
          onClick={openCreate}
          className="inline-flex items-center px-4 py-2 rounded-lg text-sm font-medium bg-blue-600 text-white hover:bg-blue-700 transition-colors"
        >
          + Add New
        </button>
      </div>

      {/* Fetch error */}
      {rowsError && (
        <div className="bg-red-50 border border-red-200 rounded-lg px-4 py-3 text-red-600 text-sm flex-shrink-0">
          {rowsError}
        </div>
      )}

      {/* Table — always mounted; loading overlay is shown inside when fetching */}
      <DynamicTable
        columns={listColumns}
        rows={rows}
        pkField={pkField}
        onEdit={openEdit}
        onDelete={handleDelete}
        onViewLogs={(pkValue) => setLogModal({ open: true, pkValue })}
        total={total}
        page={page}
        pageSize={PAGE_SIZE}
        onPageChange={setPage}
        filters={filters}
        onFilterChange={handleFilterChange}
        loading={rowsLoading}
      />

      {/* Log Viewer Modal */}
      <LogViewerModal
        isOpen={logModal.open}
        onClose={() => setLogModal({ open: false, pkValue: null })}
        sheetName={decodedSheet}
        pkValue={logModal.pkValue}
      />

      {/* Edit/Create Modal */}
      {modalOpen && (
        <div
          className="fixed top-0 left-0 right-0 bottom-0 z-[9999] flex items-center justify-center bg-black bg-opacity-50"
          onClick={(e) => { if (e.target === e.currentTarget) closeModal() }}
        >
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-lg mx-4 flex flex-col max-h-[90vh]">

            {/* Header — flex-shrink-0 */}
            <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100 flex-shrink-0">
              <h2 className="text-lg font-semibold text-gray-800">
                {editRow
                  ? <>Edit — {decodedSheet} — <span className="text-purple-700">{editRow[pkField]}</span></>
                  : `Create — ${decodedSheet}`}
              </h2>
              <button
                onClick={closeModal}
                className="text-gray-400 hover:text-gray-600 text-xl font-bold leading-none"
                aria-label="Close"
              >
                ×
              </button>
            </div>

            {/* Scrollable body — overflow-y-auto flex-1 */}
            <div className="overflow-y-auto flex-1 px-6 py-5">
              <DynamicForm
                columns={allColumns}
                initialData={editRow}
                isEdit={Boolean(editRow)}
                onSubmit={handleSubmit}
                onCancel={closeModal}
                submitting={submitting}
                submitError={submitError}
              />
            </div>

            {/* Footer — flex-shrink-0 */}
            <div className="flex-shrink-0 border-t border-gray-100 rounded-b-2xl px-6 py-3 flex justify-end gap-3">
              <button
                type="button"
                onClick={closeModal}
                className="text-sm text-gray-500 hover:text-gray-700 font-medium px-4 py-1.5 rounded-lg hover:bg-gray-100 transition-colors"
              >
                Cancel
              </button>
              <button
                type="submit"
                form="dynamic-form"
                disabled={submitting}
                className="px-4 py-2 rounded-lg text-sm font-medium bg-blue-600 text-white hover:bg-blue-700 disabled:bg-blue-400 transition-colors"
              >
                {submitting ? 'Saving...' : editRow ? 'Update' : 'Create'}
              </button>
            </div>

          </div>
        </div>
      )}
    </div>
  )
}
