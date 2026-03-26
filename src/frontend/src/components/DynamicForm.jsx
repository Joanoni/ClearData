import React, { useState, useEffect } from 'react'

/**
 * DynamicForm
 * @param {Object[]} columns    - full column config array for the sheet
 * @param {Object}   initialData - row data for edit mode (null for create)
 * @param {boolean}  isEdit      - true = edit mode, false = create mode
 * @param {Function} onSubmit    - async (formData) => void
 * @param {Function} onCancel    - called when user cancels
 * @param {boolean}  submitting  - external loading state
 * @param {string}   submitError - error message from API
 */
export default function DynamicForm({
  columns,
  initialData,
  isEdit,
  onSubmit,
  onCancel,
  submitting,
  submitError,
}) {
  const [formData, setFormData] = useState({})
  const [fieldErrors, setFieldErrors] = useState({})

  // Initialize form data from initialData or empty strings
  useEffect(() => {
    if (!columns) return
    const initial = {}
    columns.forEach((col) => {
      if (initialData && initialData[col.display_name] !== undefined) {
        initial[col.display_name] = String(initialData[col.display_name])
      } else {
        initial[col.display_name] = ''
      }
    })
    setFormData(initial)
    setFieldErrors({})
  }, [columns, initialData])

  const handleChange = (displayName, value) => {
    setFormData((prev) => ({ ...prev, [displayName]: value }))
    // Clear field error on change
    if (fieldErrors[displayName]) {
      setFieldErrors((prev) => ({ ...prev, [displayName]: null }))
    }
  }

  const validate = () => {
    const errors = {}
    columns.forEach((col) => {
      if (col.is_required) {
        const val = formData[col.display_name]
        if (val === undefined || val === null || String(val).trim() === '') {
          errors[col.display_name] = `${col.display_name} is required.`
        }
      }
    })
    return errors
  }

  const handleSubmit = (e) => {
    e.preventDefault()
    const errors = validate()
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors)
      return
    }
    onSubmit(formData)
  }

  const renderField = (col) => {
    const value = formData[col.display_name] ?? ''
    const isReadOnly = isEdit && col.is_primary_key
    const baseClass = `w-full border rounded-lg px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 ${
      isReadOnly ? 'bg-gray-100 text-gray-500 cursor-not-allowed' : 'border-gray-300'
    } ${fieldErrors[col.display_name] ? 'border-red-400' : ''}`

    switch (col.type) {
      case 'number':
        return (
          <input
            type="number"
            value={value}
            onChange={(e) => handleChange(col.display_name, e.target.value)}
            readOnly={isReadOnly}
            disabled={isReadOnly}
            className={baseClass}
          />
        )
      case 'date':
        return (
          <input
            type="date"
            value={value}
            onChange={(e) => handleChange(col.display_name, e.target.value)}
            readOnly={isReadOnly}
            disabled={isReadOnly}
            className={baseClass}
          />
        )
      case 'select':
        return (
          <select
            value={value}
            onChange={(e) => handleChange(col.display_name, e.target.value)}
            disabled={isReadOnly}
            className={baseClass}
          >
            <option value="">-- Select --</option>
            {(col.select_options || []).map((opt) => (
              <option key={opt} value={opt}>
                {opt}
              </option>
            ))}
          </select>
        )
      case 'text':
      default:
        return (
          <input
            type="text"
            value={value}
            onChange={(e) => handleChange(col.display_name, e.target.value)}
            readOnly={isReadOnly}
            disabled={isReadOnly}
            className={baseClass}
          />
        )
    }
  }

  if (!columns || columns.length === 0) return null

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {columns.map((col) => (
        <div key={col.display_name}>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            {col.display_name}
            {col.is_required && <span className="text-red-500 ml-1">*</span>}
            {isEdit && col.is_primary_key && (
              <span className="ml-2 text-xs text-gray-400">(read-only)</span>
            )}
          </label>
          {renderField(col)}
          {fieldErrors[col.display_name] && (
            <p className="text-red-500 text-xs mt-1">{fieldErrors[col.display_name]}</p>
          )}
        </div>
      ))}

      {submitError && (
        <div className="bg-red-50 border border-red-200 rounded-lg px-3 py-2 text-red-600 text-sm">
          {submitError}
        </div>
      )}

      <div className="flex justify-end space-x-3 pt-2">
        <button
          type="button"
          onClick={onCancel}
          className="px-4 py-2 rounded-lg text-sm font-medium border border-gray-300 text-gray-700 hover:bg-gray-50 transition-colors"
        >
          Cancel
        </button>
        <button
          type="submit"
          disabled={submitting}
          className="px-4 py-2 rounded-lg text-sm font-medium bg-blue-600 text-white hover:bg-blue-700 disabled:bg-blue-400 transition-colors"
        >
          {submitting ? 'Saving...' : isEdit ? 'Update' : 'Create'}
        </button>
      </div>
    </form>
  )
}
