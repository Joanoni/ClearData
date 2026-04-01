import React from 'react'
import { NavLink, useNavigate } from 'react-router-dom'
import { useConfig } from '../context/ConfigContext'
import { useAuth } from '../context/AuthContext'

export default function Sidebar() {
  const { config, configLoading, configError } = useConfig()
  const { logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/login', { replace: true })
  }

  const navLinkClass = ({ isActive }) =>
    `block px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
      isActive
        ? 'bg-blue-600 text-white'
        : 'text-gray-300 hover:bg-gray-700 hover:text-white'
    }`

  return (
    <aside className="w-56 min-h-screen bg-gray-900 flex flex-col">
      <div className="px-4 py-5 border-b border-gray-700">
        <span className="text-white font-bold text-lg tracking-wide">ClearData</span>
      </div>

      <nav className="flex-1 px-3 py-4 space-y-1">
        <NavLink to="/" end className={navLinkClass}>
          🏠 Home
        </NavLink>

        {/* <NavLink to="/ai" className={navLinkClass}>
          🤖 AI Assistant
        </NavLink> */}

        {configLoading && (
          <p className="text-gray-500 text-xs px-4 py-2">Loading sheets...</p>
        )}

        {configError && (
          <p className="text-red-400 text-xs px-4 py-2">⚠ {configError}</p>
        )}

        {config?.sheets?.map((sheet) => (
          <NavLink
            key={sheet.sheet_name}
            to={`/sheets/${encodeURIComponent(sheet.sheet_name)}`}
            className={navLinkClass}
          >
            📋 {sheet.sheet_name}
          </NavLink>
        ))}
      </nav>

      <div className="px-3 py-4 border-t border-gray-700 space-y-1">
        <NavLink to="/change-password" className={navLinkClass}>
          🔑 Alterar Senha
        </NavLink>
        <button
          onClick={handleLogout}
          className="w-full text-left px-4 py-2 rounded-lg text-sm font-medium text-gray-300 hover:bg-gray-700 hover:text-white transition-colors"
        >
          🚪 Logout
        </button>
      </div>
    </aside>
  )
}
