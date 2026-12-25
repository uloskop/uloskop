import type { AuthUser } from '~/types/api'
import { ApiError } from '~/composables/useApi'

export function useAuth() {
  const user = useState<AuthUser | null>('auth:user', () => null)
  const initialized = useState<boolean>('auth:initialized', () => false)
  const loading = useState<boolean>('auth:loading', () => false)
  const { request } = useApi()

  async function fetchMe(force = false): Promise<AuthUser | null> {
    if (initialized.value && !force) {
      return user.value
    }
    loading.value = true
    try {
      const me = await request<AuthUser>('/me')
      user.value = me
      return me
    }
    catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        user.value = null
        return null
      }
      user.value = null
      return null
    }
    finally {
      initialized.value = true
      loading.value = false
    }
  }

  async function login(email: string, password: string): Promise<void> {
    await request<{ ok: boolean }>('/auth/login', {
      method: 'POST',
      body: { email, password },
    })
    await fetchMe(true)
  }

  async function logout(): Promise<void> {
    // Clear the local state only after the server confirmed: otherwise the page would
    // look logged out while the session cookie still works.
    await request<{ ok: boolean }>('/auth/logout', {
      method: 'POST',
    })
    clearUser()
  }

  function clearUser(): void {
    try { localStorage.removeItem('uloskop-wifi') } catch {} // Wi-Fi kept by the scale setup page
    user.value = null
    initialized.value = true
  }

  return {
    user,
    initialized,
    loading,
    fetchMe,
    login,
    logout,
    clearUser,
  }
}
