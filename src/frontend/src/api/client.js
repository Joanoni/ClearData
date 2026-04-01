import axios from 'axios'

const TOKEN_KEY = 'cleardata_token'

const apiClient = axios.create({
  baseURL: '/api',
})

// Request interceptor: attach JWT from localStorage
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem(TOKEN_KEY)
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// Response interceptor: on 401, clear token and redirect to /login
// Pass { skipAuthRedirect: true } in the request config to suppress the redirect
// (used by ChangePasswordPage where 401 means "wrong current password", not expired token)
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (
      error.response &&
      error.response.status === 401 &&
      !error.config?.skipAuthRedirect
    ) {
      localStorage.removeItem(TOKEN_KEY)
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export { TOKEN_KEY }
export default apiClient
