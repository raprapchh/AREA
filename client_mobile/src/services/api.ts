import * as ExpoLinking from 'expo-linking'
import Constants from 'expo-constants'
import { Platform } from 'react-native'
const DEFAULT_API_BASE_URL = 'http://localhost:8080'

function isPrivateIPv4(host: string): boolean {
  const m = host.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/)
  if (!m) return false
  const a = parseInt(m[1], 10); const b = parseInt(m[2], 10)
  if (a === 10) return true
  if (a === 172 && b >= 16 && b <= 31) return true
  if (a === 192 && b === 168) return true
  return false
}

function detectApiBaseUrl(): string {
  const fromEnv = (process.env.EXPO_PUBLIC_API_BASE_URL || '').trim()
  if (fromEnv) return fromEnv.replace(/\/$/, '')

  const fromExtra = (Constants as any)?.expoConfig?.extra?.apiBaseUrl
  if (fromExtra && typeof fromExtra === 'string') {
    return fromExtra.replace(/\/$/, '')
  }

  const hostUri = (Constants as any)?.expoConfig?.hostUri || (Constants as any)?.manifest?.debuggerHost
  if (hostUri && typeof hostUri === 'string') {
    const clean = hostUri.split('/')[0]
    const host = clean.split(':')[0]
    if (isPrivateIPv4(host)) {
      return `http://${host}:8080`
    }
  }

  if (Platform.OS === 'android') return 'http://10.0.2.2:8080'
  return DEFAULT_API_BASE_URL
}

let API_BASE_URL: string = detectApiBaseUrl()

export function getApiBaseUrl(): string {
  return API_BASE_URL
}

export function withNgrokBypass(input: string): string {
  try {
    const u = new URL(input)
    const host = u.hostname || u.host
    if (/ngrok/.test(host)) {
      if (!u.searchParams.has('ngrok-skip-browser-warning')) {
        u.searchParams.set('ngrok-skip-browser-warning', 'true')
      }
    }
    return u.toString()
  } catch {
    return input
  }
}

export function getAssetsBaseUrl(): string {
  const fromEnv = (process.env.EXPO_PUBLIC_WEB_BASE_URL || '').trim()
  if (fromEnv) return fromEnv.replace(/\/$/, '')
  try {
    const api = getApiBaseUrl()
    const u = new URL(api)
    const protocol = u.protocol || 'http:'
    const host = u.hostname
    return `${protocol}//${host}:8081`
  } catch {
    return 'http://localhost:8081'
  }
}

export interface User {
  id: string
  email: string
  username: string
  first_name: string
  last_name: string
  is_active: boolean
  is_admin: boolean
  created_at: string
  updated_at: string
}

export interface AuthResponse {
  token: string
  user: User
}

export interface Service {
  id: string
  name: string
  display_name: string
  description: string
  icon_url: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Action {
  id: string
  service_id: string
  name: string
  display_name: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Reaction {
  id: string
  service_id: string
  name: string
  display_name: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Area {
  id: string
  user_id: string
  action_id: string
  reaction_id: string
  name: string
  description: string
  is_active: boolean
  is_favorite: boolean
  trigger_count: number
  last_triggered?: string
  created_at: string
  updated_at: string
  action?: Action
  reaction?: Reaction
}

export interface Hook {
  id: string
  area_id: string
  is_active: boolean
  last_check?: string
  last_checked?: string
  next_check?: string
  created_at: string
  updated_at: string
  area?: Area
}

export interface AreaExecution {
  id: string
  area_id: string
  status: string
  message: string
  error?: string
  executed_at: string
  created_at: string
}

export function setApiBaseUrl(url: string) {
  if (url && typeof url === 'string') {
    API_BASE_URL = url.replace(/\/$/, '')
  }
}

class ApiService {
  private token: string | null = null
  

  setToken(token: string) {
    this.token = token
  }

  clearToken() {
    this.token = null
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = withNgrokBypass(`${API_BASE_URL}${endpoint}`)
    const headersObj: Record<string, string> = { 'Content-Type': 'application/json' }

    if (options.headers) {
      const h = options.headers as HeadersInit
      if (typeof (global as any).Headers !== 'undefined' && h instanceof (global as any).Headers) {
        ;(h as Headers).forEach((value, key) => { headersObj[key] = value })
      } else if (Array.isArray(h)) {
        for (const [key, value] of h) headersObj[key] = String(value)
      } else {
        Object.assign(headersObj, h as Record<string, string>)
      }
    }

    if (this.token) headersObj['Authorization'] = `Bearer ${this.token}`

    try {
      const h = new URL(url).hostname
      if (/ngrok/i.test(h)) headersObj['ngrok-skip-browser-warning'] = 'true'
    } catch {}

    const response = await fetch(url, {
      ...options,
      headers: headersObj,
    })

    if (!response.ok) {
      let message = `HTTP ${response.status}`
      try {
        const errJson = await response.json()
        message = errJson?.error || message
      } catch {
        try {
          const text = await response.text()
          message = text?.slice(0, 200) || message
        } catch {}
      }
      throw new Error(message)
    }

    if (response.status === 204) {
      return undefined as unknown as T
    }

    const contentType = (response.headers.get('content-type') || '').toLowerCase()
    if (contentType.includes('application/json')) {
      return response.json()
    }
    const text = await response.text()
    try { return JSON.parse(text) as T } catch {}
    return undefined as unknown as T
  }

  async register(data: {
    email: string
    username: string
    password: string
    first_name?: string
    last_name?: string
  }): Promise<AuthResponse> {
    return this.request<AuthResponse>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async login(data: { email: string; password: string }): Promise<AuthResponse> {
    return this.request<AuthResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async refreshToken(): Promise<AuthResponse> {
    return this.request<AuthResponse>('/auth/refresh', {
      method: 'POST',
    })
  }

  async googleAuth(redirect?: string): Promise<{ auth_url: string }> {
    const finalRedirect = redirect ?? ExpoLinking.createURL('oauth/google')
    const query = `?redirect=${encodeURIComponent(finalRedirect)}`
    return this.request<{ auth_url: string }>(`/auth/google${query}`)
  }

  async githubAuth(redirect?: string): Promise<{ auth_url: string }> {
    const finalRedirect = redirect ?? ExpoLinking.createURL('oauth/github')
    const query = `?redirect=${encodeURIComponent(finalRedirect)}`
    return this.request<{ auth_url: string }>(`/auth/github${query}`)
  }

  async getServices(): Promise<Service[]> {
    return this.request<Service[]>('/api/services')
  }

  async subscribeToService(serviceId: string): Promise<{ message: string }> {
    return this.request<{ message: string }>(`/api/services/${serviceId}/subscribe`, {
      method: 'POST',
    })
  }

  async getUserSubscriptions(): Promise<any[]> {
    return this.request<any[]>(`/api/services/user/subscriptions`)
  }

  async unsubscribeFromService(serviceId: string): Promise<void> {
    await this.request<void>(`/api/services/${serviceId}/unsubscribe`, {
      method: 'DELETE',
    })
  }

  async getActions(): Promise<Action[]> {
    return this.request<Action[]>('/api/actions')
  }

  async getReactions(): Promise<Reaction[]> {
    return this.request<Reaction[]>('/api/reactions')
  }

  async getAreas(favoriteOnly?: boolean): Promise<Area[]> {
    const url = favoriteOnly ? '/api/areas?favorite=true' : '/api/areas'
    return this.request<Area[]>(url)
  }

  async getArea(id: string): Promise<Area> {
    return this.request<Area>(`/api/areas/${id}`)
  }

  async getSystemStatus(): Promise<{ recent_executions: Array<{ id: string; message: string }> }> {
    return this.request<{ recent_executions: Array<{ id: string; message: string }> }>(`/api/system/status`)
  }

  async getActionParams(actionId: string): Promise<{ parameters: any[] }> {
    return this.request<{ parameters: any[] }>(`/api/params/actions/${actionId}`)
  }

  async getReactionParams(reactionId: string): Promise<{ parameters: any[] }> {
    return this.request<{ parameters: any[] }>(`/api/params/reactions/${reactionId}`)
  }

  async validateActionParams(actionId: string, params: Record<string, any>): Promise<{ valid: boolean }> {
    return this.request<{ valid: boolean }>(`/api/params/actions/${actionId}/validate`, {
      method: 'POST',
      body: JSON.stringify({ params }),
    })
  }

  async validateReactionParams(reactionId: string, params: Record<string, any>): Promise<{ valid: boolean }> {
    return this.request<{ valid: boolean }>(`/api/params/reactions/${reactionId}/validate`, {
      method: 'POST',
      body: JSON.stringify({ params }),
    })
  }

  async getProfile(): Promise<User> {
    return this.request<User>('/api/profile')
  }

  async getUserProfile(): Promise<User> {
    return this.request<User>('/api/users/profile')
  }

  async updateProfile(data: {
    username?: string
    email?: string
    first_name?: string
    last_name?: string
  }): Promise<User> {
    return this.request<User>('/api/users/profile', {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  }

  async createArea(data: {
    action_id: string
    reaction_id: string
    name: string
    description?: string
    action_params?: Record<string, any>
    reaction_params?: Record<string, any>
  }): Promise<Area> {
    return this.request<Area>('/api/areas', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async updateArea(id: string, data: Partial<Area>): Promise<Area> {
    return this.request<Area>(`/api/areas/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  }

  async updateAreaParams(id: string, data: { action_params?: Record<string, any>; reaction_params?: Record<string, any> }): Promise<{ action_params: Record<string, any>; reaction_params: Record<string, any> }> {
    return this.request<{ action_params: Record<string, any>; reaction_params: Record<string, any> }>(`/api/areas/${id}/params`, {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  }

  async deleteArea(id: string): Promise<{ message: string }> {
    return this.request<{ message: string }>(`/api/areas/${id}`, {
      method: 'DELETE',
    })
  }

  async triggerArea(id: string): Promise<{ message: string }> {
    return this.request<{ message: string }>(`/api/areas/${id}/trigger`, {
      method: 'POST',
    })
  }

  async toggleFavorite(id: string): Promise<{ message: string; is_favorite: boolean }> {
    return this.request<{ message: string; is_favorite: boolean }>(`/api/areas/${id}/favorite`, {
      method: 'PUT',
    })
  }

  async getAreaParams(id: string): Promise<{ action_params: Record<string, any>; reaction_params: Record<string, any> }> {
    return this.request<{ action_params: Record<string, any>; reaction_params: Record<string, any> }>(`/api/areas/${id}/params`)
  }

  async getAreaExecutions(id: string): Promise<AreaExecution[]> {
    return this.request<AreaExecution[]>(`/api/areas/${id}/executions`)
  }

  async getHooks(): Promise<Hook[]> {
    return this.request<Hook[]>('/api/hooks')
  }

  async getAbout(): Promise<{
    client: { host: string }
    server: {
      current_time: number
      services: Array<{
        name: string
        actions: Array<{ name: string; description: string }>
        reactions: Array<{ name: string; description: string }>
      }>
    }
  }> {
    return this.request('/about.json')
  }

  async getConnections(): Promise<{ connections: any[] }> {
    return this.request<{ connections: any[] }>('/api/connections')
  }

  async connectGoogle(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `&return=${encodeURIComponent(returnTo)}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/google?platform=mobile${q}`, { method: 'POST' })
  }

  async connectDiscord(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `&return=${encodeURIComponent(returnTo)}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/discord?platform=mobile${q}`, { method: 'POST' })
  }

  async connectOutlook(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `&return=${encodeURIComponent(returnTo)}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/outlook?platform=mobile${q}`, { method: 'POST' })
  }

  async connectGitHub(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/github${q}`, { method: 'POST' })
  }

  async connectDropbox(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/dropbox${q}`, { method: 'POST' })
  }

  async connectSpotify(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/spotify${q}`, { method: 'POST' })
  }

  async connectX(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/x${q}`, { method: 'POST' })
  }

  async connectTrello(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/trello${q}`, { method: 'POST' })
  }

  async connectGitLab(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/gitlab${q}`, { method: 'POST' })
  }

  async connectTwitch(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/twitch${q}`, { method: 'POST' })
  }

  async connectLinkedIn(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/linkedin${q}`, { method: 'POST' })
  }

  async connectNotion(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/notion${q}`, { method: 'POST' })
  }

  async connectReddit(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/reddit${q}`, { method: 'POST' })
  }

  async connectDribbble(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/dribbble${q}`, { method: 'POST' })
  }

  async connectTodoist(returnTo?: string): Promise<{ auth_url: string }> {
    const q = returnTo ? `?platform=mobile&return=${encodeURIComponent(returnTo)}` : '?platform=mobile'
    return this.request<{ auth_url: string }>(`/api/connections/todoist${q}`, { method: 'POST' })
  }

  async disconnectService(service: string): Promise<{ message: string }> {
    return this.request<{ message: string }>(`/api/connections/${service}`, { method: 'DELETE' })
  }

  async checkConnection(service: string): Promise<{ connected: boolean }> {
    return this.request<{ connected: boolean }>(`/api/connections/${service}/status`)
  }
}

export const apiService = new ApiService()
