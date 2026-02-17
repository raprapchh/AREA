const API_BASE_URL = 'http://localhost:8080'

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
  type?: string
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

class ApiService {
  private token: string | null = null

  constructor() {
    this.token = localStorage.getItem('token')
  }

  setToken(token: string) {
    this.token = token
    localStorage.setItem('token', token)
  }

  clearToken() {
    this.token = null
    localStorage.removeItem('token')
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = `${API_BASE_URL}${endpoint}`
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...(options.headers as Record<string, string>),
    }

    if (this.token) {
      headers.Authorization = `Bearer ${this.token}`
    }

    const response = await fetch(url, {
      ...options,
      headers,
    })

    if (!response.ok) {
      let errMsg = `HTTP ${response.status}`
      try {
        const payload = await response.json()
        if (payload && payload.error) errMsg = payload.error
      } catch {}
      throw new Error(errMsg)
    }

    if (response.status === 204) {
      return undefined as unknown as T
    }

    return response.json()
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

  async googleAuth(): Promise<{ auth_url: string }> {
    const response = await fetch(`${API_BASE_URL}/auth/google`)
    if (!response.ok) {
      throw new Error('Failed to get Google auth URL')
    }
    return response.json()
  }

  async githubAuth(): Promise<{ auth_url: string }> {
    const response = await fetch(`${API_BASE_URL}/auth/github`)
    if (!response.ok) {
      throw new Error('Failed to get GitHub auth URL')
    }
    return response.json()
  }

  async getServices(): Promise<Service[]> {
    return this.request<Service[]>('/api/services')
  }

  async subscribeToService(serviceId: string): Promise<{ message: string; subscription?: any }> {
    return this.request<{ message: string; subscription?: any }>(`/api/services/${serviceId}/subscribe`, {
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

  async getHooks(): Promise<Hook[]> {
    return this.request<Hook[]>('/api/hooks')
  }

  async getSystemStatus(): Promise<{ recent_executions: AreaExecution[] }> {
    return this.request<{ recent_executions: AreaExecution[] }>('/api/system/status')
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

  async getArea(id: string): Promise<Area> {
    return this.request<Area>(`/api/areas/${id}`)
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

  async updateAreaParams(id: string, data: { action_params?: Record<string, any>; reaction_params?: Record<string, any> }): Promise<{ action_params: Record<string, any>; reaction_params: Record<string, any> }> {
    return this.request<{ action_params: Record<string, any>; reaction_params: Record<string, any> }>(`/api/areas/${id}/params`, {
      method: 'PUT',
      body: JSON.stringify(data),
    })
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

  async getConnections(): Promise<{ connections: any[] }> {
    return this.request<{ connections: any[] }>('/api/connections')
  }

  async connectGoogle(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/google${q}`, { method: 'POST' })
  }

  async connectDiscord(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/discord${q}`, { method: 'POST' })
  }

  async connectOutlook(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/outlook${q}`, { method: 'POST' })
  }

  async connectSpotify(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/spotify${q}`, { method: 'POST' })
  }

  async connectGitHub(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/github${q}`, { method: 'POST' })
  }

  async connectDropbox(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/dropbox${q}`, { method: 'POST' })
  }

  async connectDribbble(opts?: { returnTo?: string }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/dribbble${q}`, { method: 'POST' })
  }

  async connectX(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/x${q}`, { method: 'POST' })
  }

  async connectNotion(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/notion${q}`, { method: 'POST' })
  }
    
  async connectTrello(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/trello${q}`, { method: 'POST' })
  }

  async connectGitLab(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/gitlab${q}`, { method: 'POST' })
  }

  async connectTodoist(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/todoist${q}`, { method: 'POST' })
  }

  async getTodoistProjects(): Promise<{ projects: Array<{ id: string; name: string; color: string }> }> {
    return this.request<{ projects: Array<{ id: string; name: string; color: string }> }>('/api/connections/todoist/projects')
  }

  async getTodoistTasks(projectId?: string): Promise<{ tasks: Array<{ id: string; content: string; description: string; project_id: string }> }> {
    const url = projectId ? `/api/connections/todoist/tasks?project_id=${projectId}` : '/api/connections/todoist/tasks'
    return this.request<{ tasks: Array<{ id: string; content: string; description: string; project_id: string }> }>(url)
  }

  async connectLinkedIn(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/linkedin${q}`, { method: 'POST' })
  }

  async connectTwitch(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/twitch${q}`, { method: 'POST' })
  }

  async connectReddit(opts?: { returnTo?: string; platform?: 'web' | 'mobile' }): Promise<{ auth_url: string }> {
    const params = new URLSearchParams()
    if (opts?.platform) params.set('platform', opts.platform)
    if (opts?.returnTo) params.set('return', opts.returnTo)
    const q = params.toString() ? `?${params.toString()}` : ''
    return this.request<{ auth_url: string }>(`/api/connections/reddit${q}`, { method: 'POST' })
  }

  async disconnectService(service: string): Promise<{ message: string }> {
    return this.request<{ message: string }>(`/api/connections/${service}`, {
      method: 'DELETE',
    })
  }

  async checkConnection(service: string): Promise<{ connected: boolean }> {
    return this.request<{ connected: boolean }>(`/api/connections/${service}/status`)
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
}

export const apiService = new ApiService()
