import request from './request'

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  user: {
    id: number
    username: string
    name: string
    role: string
    avatar: string
    created_at: string
  }
}

export interface UserInfo {
  id: number
  username: string
  name: string
  role: string
  avatar: string
  created_at: string
}

export const authApi = {
  // 登录
  async login(username: string, password: string): Promise<LoginResponse> {
    const response = await request.post<LoginResponse>('/auth/login', {
      username,
      password,
    })
    return response.data
  },

  // 获取当前用户信息
  async getCurrentUser(): Promise<UserInfo> {
    const response = await request.get<UserInfo>('/auth/me')
    return response.data
  },
}

export default authApi
