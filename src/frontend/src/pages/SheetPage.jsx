import React, { useState, useEffect, useCallback, useRef } from 'react'
import { useParams } from 'react-router-dom'
import apiClient from '../api/client'
import { useConfig } from '../context/ConfigContext'
import DynamicTable from '../components/DynamicTable'
import DynamicForm from '../components/DynamicForm'

export default function SheetPage() {
  const { sheetName } = useParams()
  const { config } = useConfig()
  const decodedSheet = decodeURIComponent(sheetName)

  const [rows, setRows] = useState([])
  const [rowsLoading, setRowsLoading] = useState(true)
  const [rowsError, setRowsError] = useState(null)

  // Modal state
  const [modalOpen, setModalOpen] = useState(false)
  const [editRow, setEditRow] = useState(null) // null = create mode
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState(null)

  // Toast notification state
  const [toast, setToast] = useState(null) // { message, type }
  const toastTimerRef = useRef(null)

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

  // Auto-dismiss toast after 3 seconds
  const showToast = useCallback((message) => {
    if (toastTimerRef.current) clearTimeout(toastTimerRef.current)
    setToast(message)
    toastTimerRef.current = setTimeout(() => setToast(null), 3000)
  }, [])

  // Cleanup timer on unmount
  useEffect(() => {
    return () => {
      if (toastTimerRef.current) clearTimeout(toastTimerRef.current)
    }
  }, [])

  const fetchRows = useCallback(() => {
    setRowsLoading(true)
    setRowsError(null)
    apiClient
      .get(`/sheets/${encodeURIComponent(decodedSheet)}/rows`)
      .then((res) => {
        const data = res.data
        setRows(Array.isArray(data) ? data : [])
      })
      .catch((err) => {
        setRowsError(err.response?.data?.error || 'Failed to load rows')
      })
      .finally(() => setRowsLoading(false))
  }, [decodedSheet])

  useEffect(() => {
    fetchRows()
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
        fetchRows()
        showToast('Row updated successfully.')
      } else {
        // Create mode: POST /api/sheets/:sheet/rows
        await apiClient.post(
          `/sheets/${encodeURIComponent(decodedSheet)}/rows`,
          formData
        )
        closeModal()
        fetchRows()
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
      fetchRows()
      showToast('Row deleted successfully.')
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to delete record')
    }
  }

  return (
    <div className="space-y-6">
      {/* Toast notification */}
      {toast && (
        <div className="fixed top-4 right-4 z-50 bg-green-600 text-white text-sm font-medium px-5 py-3 rounded-lg shadow-lg transition-opacity">
          {toast}
        </div>
      )}

      {/* Header */}
      <div className="flex items-center justify-between">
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
        <div className="bg-red-50 border border-red-200 rounded-lg px-4 py-3 text-red-600 text-sm">
          {rowsError}
        </div>
      )}

      {/* Table / loading / empty states */}
      {rowsLoading ? (
        <div className="flex items-center justify-center h-40">
          <p className="text-gray-500">Loading...</p>
        </div>
      ) : rows.length === 0 ? (
        <div className="flex items-center justify-center h-40 bg-white rounded-2xl border border-gray-200">
          <p className="text-gray-400 text-sm">No records found. Click &ldquo;+ Add New&rdquo; to create one.</p>
        </div>
      ) : (
        <DynamicTable
          columns={listColumns}
          rows={rows}
          pkField={pkField}
          onEdit={openEdit}
          onDelete={handleDelete}
        />
      )}

      {/* Modal */}
      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-40">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-lg mx-4 max-h-[90vh] overflow-y-auto">
            <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100">
              <h2 className="text-lg font-semibold text-gray-800">
                {editRow ? `Edit — ${decodedSheet}` : `Create — ${decodedSheet}`}
              </h2>
              <button
                onClick={closeModal}
                className="text-gray-400 hover:text-gray-600 text-xl font-bold leading-none"
              >
                ×
              </button>
            </div>
            <div className="px-6 py-5">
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
          </div>
        </div>
      )}
    </div>
  )
}
