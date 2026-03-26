import React, { createContext, useContext, useState, useEffect } from 'react'
import apiClient from '../api/client'
import { useAuth } from './AuthContext'

const ConfigContext = createContext(null)

export function ConfigProvider({ children }) {
  const { isAuthenticated } = useAuth()
  const [config, setConfig] = useState(null)
  const [configLoading, setConfigLoading] = useState(false)
  const [configError, setConfigError] = useState(null)

  useEffect(() => {
    if (!isAuthenticated) {
      setConfig(null)
      return
    }
    setConfigLoading(true)
    setConfigError(null)
    apiClient.get('/config')
      .then((res) => {
        setConfig(res.data)
      })
      .catch((err) => {
        setConfigError(err.response?.data?.error || 'Failed to load config')
      })
      .finally(() => setConfigLoading(false))
  }, [isAuthenticated])

  return (
    <ConfigContext.Provider value={{ config, configLoading, configError }}>
      {children}
    </ConfigContext.Provider>
  )
}

export function useConfig() {
  return useContext(ConfigContext)
}
