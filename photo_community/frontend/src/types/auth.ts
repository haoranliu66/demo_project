export interface AuthUser {
  id?: string
  user_id?: string
  username: string
  status?: number
  points_balance: string
  registered_geo?: string
  group_ids?: string[]
  created_at?: string
  updated_at?: string
}

export interface UserProfile {
  user_id: string
  username: string
  points_balance: string
  registered_geo?: string
  group_ids: string[]
}

export interface LoginResponse {
  token: string
  token_type?: string
  expires_in?: number
  user: AuthUser
}

export interface CurrentUserResponse {
  user: AuthUser
}

export interface RegisterResponse {
  user: AuthUser
}

export const normalizeAuthUser = (user: AuthUser): UserProfile => ({
  user_id: user.user_id ?? user.id ?? '',
  username: user.username,
  points_balance: user.points_balance ?? '0',
  registered_geo: user.registered_geo,
  group_ids: user.group_ids ?? [],
})
