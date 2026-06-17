import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { UserProfile } from '../types/auth'

interface AuthState {
  token: string | null
  profile: UserProfile | null
  login: (token: string, profile: UserProfile) => void
  logout: () => void
  setProfile: (profile: UserProfile) => void
  checkHasGroup: (groupId: string) => boolean
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: null,
      profile: null,
      login: (token, profile) => set({ token, profile }),
      logout: () => set({ token: null, profile: null }),
      setProfile: (profile) => set({ profile }),
      checkHasGroup: (groupId) => {
        if (!groupId || groupId === '0') {
          return true
        }

        return (get().profile?.group_ids ?? []).includes(groupId)
      },
    }),
    { name: 'auth-storage' },
  ),
)
