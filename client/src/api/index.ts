const BASE_URL = '/api'

export const tokenStorage = {
  getAccessToken: () => localStorage.getItem('access_token'),
  getRefreshToken: () => localStorage.getItem('refresh_token'),
  setTokens: (accessToken: string, refreshToken: string) => {
    localStorage.setItem('access_token', accessToken)
    localStorage.setItem('refresh_token', refreshToken)
  },
  clear: () => {
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    localStorage.removeItem('user')
  },
}

let isRefreshing = false
let failedQueue: Array<(token: string) => void> = []

const refreshToken = async (): Promise<string> => {
  const refreshTokenValue = tokenStorage.getRefreshToken()
  if (!refreshTokenValue) {
    tokenStorage.clear()
    window.location.href = '/login'
    throw new Error('no refresh token')
  }

  const response = await fetch(`${BASE_URL}/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refreshTokenValue }),
  })

  if (!response.ok) {
    tokenStorage.clear()
    window.location.href = '/login'
    throw new Error('refresh token failed')
  }

  const data = await response.json()
  localStorage.setItem('access_token', data.access_token)
  return data.access_token
}

const request = async <T = any>(
  path: string,
  options: RequestInit = {},
): Promise<{ data: T }> => {
  const token = tokenStorage.getAccessToken()
  const headers = new Headers(options.headers)
  
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (!headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  let response = await fetch(`${BASE_URL}${path}`, {
    ...options,
    headers,
  })

  if (response.status === 401 && !path.includes('/refresh')) {
    if (isRefreshing) {
      const newToken = await new Promise<string>((resolve) => {
        failedQueue.push(resolve)
      })
      headers.set('Authorization', `Bearer ${newToken}`)
      response = await fetch(`${BASE_URL}${path}`, {
        ...options,
        headers,
      })
    } else {
      isRefreshing = true
      try {
        const newToken = await refreshToken()
        failedQueue.forEach((cb) => cb(newToken))
        failedQueue = []
        headers.set('Authorization', `Bearer ${newToken}`)
        response = await fetch(`${BASE_URL}${path}`, {
          ...options,
          headers,
        })
      } finally {
        isRefreshing = false
      }
    }
  }

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({ error: 'request failed' }))
    throw { response: { data: errorData } }
  }

  const data = await response.json()
  return { data }
}

export interface User {
  id: number
  name: string
  role_id: number
  role_name: string
  last_login: string
}

export interface Role {
  id: number
  name: string
  description: string
  can_rate: boolean
  can_create_item: boolean
  can_publish_comment: boolean
  can_manage_users: boolean
}

export interface Item {
  id: number
  title: string
  description: string
  category: string
  cover: string
  media: string
  user_id: number
  rating: number
  rating_count: number
}

export interface Score {
  id: number
  item_id: number
  user_id: number
  user_name: string
  score: number
  comment: string
  is_public: boolean
  created_at: string
  item?: Item
}

export interface LoginRequest {
  name: string
  passwd: string
}

export interface RegisterRequest {
  name: string
  passwd: string
  register_code: string
}

export interface ScoreRequest {
  score: number
  comment: string
  is_public: boolean
}

export interface GitHubBindInfo {
  bound: boolean
  github_id?: number
  github_name?: string
}

export const userApi = {
  register: (data: RegisterRequest) => request('/register', { method: 'POST', body: JSON.stringify(data) }),
  login: (data: LoginRequest) => request('/login', { method: 'POST', body: JSON.stringify(data) }),
  me: () => request<User>('/me'),
  myScores: () => request<Score[]>('/me/scores'),
  myItems: () => request<Item[]>('/me/items'),
  myGitHub: () => request<GitHubBindInfo>('/me/github'),
  unbindGitHub: () => request('/me/github', { method: 'DELETE' }),
}

export const itemApi = {
  getAll: () => request<Item[]>('/items'),
  getById: (id: number) => request<Item>(`/items/${id}`),
  create: (data: Omit<Item, 'id' | 'rating' | 'rating_count' | 'user_id'>) => 
    request('/items', { method: 'POST', body: JSON.stringify(data) }),
  update: (id: number, data: Omit<Item, 'id' | 'rating' | 'rating_count' | 'user_id'>) => 
    request(`/items/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  delete: (id: number) => request(`/items/${id}`, { method: 'DELETE' }),
  getScores: (id: number) => request<Score[]>(`/items/${id}/scores`),
  createScore: (id: number, data: ScoreRequest) => 
    request(`/items/${id}/scores`, { method: 'POST', body: JSON.stringify(data) }),
}

export const scoreApi = {
  update: (id: number, data: ScoreRequest) => 
    request(`/scores/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  updatePublic: (id: number, isPublic: boolean) => 
    request(`/scores/${id}/public`, { method: 'PUT', body: JSON.stringify({ is_public: isPublic }) }),
  delete: (id: number) => request(`/scores/${id}`, { method: 'DELETE' }),
}

export const adminApi = {
  getUsers: () => request<User[]>('/admin/users'),
  getRoles: () => request<Role[]>('/admin/roles'),
  updateUserRole: (userId: number, roleId: number) => 
    request(`/admin/users/${userId}/role`, { method: 'PUT', body: JSON.stringify({ role_id: roleId }) }),
}

export const oauthApi = {
  exchange: (code: string) => 
    request('/oauth/github/exchange', { method: 'POST', body: JSON.stringify({ code }) }),
  bind: (data: { name: string; passwd: string; github_id: number; github_name: string; action: string; register_code?: string }) =>
    request('/oauth/github/bind', { method: 'POST', body: JSON.stringify(data) }),
}

export default request