import api from '../gateway'

export type LoginData = {
  email: string
  password: string
}

export type RegisterData = {
  email: string
  password: string
  name: string
}

export type LoginResponse = {
  access_token: string
}

export type RegisterResponse = {
  user_id?: string
  access_token?: string
}

export const login = async (data: LoginData) => {
  const response = await api.post<LoginResponse>('/api/users/login', data)
  return response.data
}

export const register = async (data: RegisterData) => {
  const response = await api.post<RegisterResponse>('/api/users/register', data)
  return response.data
}
