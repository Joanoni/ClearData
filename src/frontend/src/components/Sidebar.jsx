import React from 'react'
import { NavLink, useNavigate } from 'react-router-dom'
import { useConfig } from '../context/ConfigContext'
import { useAuth } from '../context/AuthContext'

export default function Sidebar() {
  const { config, configLoading, configError } = useConfig()
  const { logout, username } = useAuth()
  const navigate = useNavigate()

  const appName = config?.app_name || 'ClearData'
  const logoPath = config?.logo_path || null

  const handleLogout = () => {
    logout()
    navigate('/login', { replace: true })
  }

  const navLinkClass = ({ isActive }) =>
    `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-150 ${
      isActive
        ? 'bg-blue-600 text-white shadow-md shadow-blue-900/40'
        : 'text-gray-400 hover:bg-gray-800 hover:text-white'
    }`

  const bottomLinkClass = ({ isActive }) =>
    `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-150 ${
      isActive
        ? 'bg-blue-600 text-white shadow-md shadow-blue-900/40'
        : 'text-gray-400 hover:bg-gray-800 hover:text-white'
    }`

  return (
    <aside className="w-60 h-screen flex flex-col bg-gray-900 border-r border-gray-800 flex-shrink-0">

      {/* ── Fixed Header: Logo + App Name + User ── */}
      <div className="flex-shrink-0 px-4 pt-0 pb-5 border-b border-gray-800">
        {/* Logo */}
        <div className="flex items-center justify-center">
          {logoPath ? (
            <img
              src={logoPath}
              alt={appName}
              className="w-20 h-20 object-contain"
            />
          ) : (
            <div className="w-14 h-14 rounded-xl bg-blue-600 flex items-center justify-center shadow-lg">
              <span className="text-white font-bold text-xl">
                {appName.charAt(0).toUpperCase()}
              </span>
            </div>
          )}
        </div>

        {/* App Name */}
        <h1 className="text-white font-bold text-base tracking-wide text-center leading-tight">
          {appName}
        </h1>

        {/* Active User */}
        {username && (
          <div className="mt-3 flex items-center gap-2 px-3 py-2 rounded-lg bg-gray-800">
            <div className="w-6 h-6 rounded-full bg-blue-600 flex items-center justify-center flex-shrink-0">
              <span className="text-white text-xs font-bold">
                {username.charAt(0).toUpperCase()}
              </span>
            </div>
            <span className="text-gray-300 text-xs font-medium truncate">{username}</span>
          </div>
        )}
      </div>

      {/* ── Scrollable Navigation ── */}
      <nav className="flex-1 overflow-y-auto px-3 py-4 space-y-1 min-h-0">
        <NavLink to="/" end className={navLinkClass}>
          <span className="text-base leading-none">🏠</span>
          <span>Home</span>
        </NavLink>

        {configLoading && (
          <div className="px-3 py-2">
            <p className="text-gray-500 text-xs">Carregando planilhas...</p>
          </div>
        )}

        {configError && (
          <div className="px-3 py-2">
            <p className="text-red-400 text-xs">⚠ {configError}</p>
          </div>
        )}

        {config?.sheets?.length > 0 && (
          <div className="pt-2">
            <p className="px-3 mb-1 text-gray-600 text-[10px] font-semibold uppercase tracking-widest">
              Planilhas
            </p>
            {config.sheets.map((sheet) => (
              <NavLink
                key={sheet.sheet_name}
                to={`/sheets/${encodeURIComponent(sheet.sheet_name)}`}
                className={navLinkClass}
              >
                <span className="text-base leading-none">📋</span>
                <span className="truncate">{sheet.sheet_name}</span>
              </NavLink>
            ))}
          </div>
        )}
      </nav>

      {/* ── Fixed Footer: Change Password + Logout ── */}
      <div className="flex-shrink-0 px-3 py-4 border-t border-gray-800 space-y-1">
        <NavLink to="/change-password" className={bottomLinkClass}>
          <span className="text-base leading-none">🔑</span>
          <span>Alterar Senha</span>
        </NavLink>
        <button
          onClick={handleLogout}
          className="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium text-gray-400 hover:bg-red-900/40 hover:text-red-300 transition-all duration-150"
        >
          <span className="text-base leading-none">🚪</span>
          <span>Logout</span>
        </button>
      </div>
    </aside>
  )
}
