import { create } from 'zustand'
import type { CurrentUserResponse } from '../types/auth'
import { normalizeAuthUser } from '../types/auth'
import api from '../utils/request'
import { toSafeInt } from '../utils/formatters'
import { useAuthStore } from './useAuthStore'

interface EconomyState {
  pointsInCents: number
  isFetching: boolean
  setPoints: (pointsStr: string) => void
  fetchCurrentBalance: () => Promise<void>
}

export const useEconomyStore = create<EconomyState>((set, get) => ({
  pointsInCents: 0,
  isFetching: false,
  setPoints: (pointsStr) => set({ pointsInCents: toSafeInt(pointsStr) }),
  fetchCurrentBalance: async () => {
    set({ isFetching: true })
    try {
      const data = await api.get<unknown, CurrentUserResponse>('/users/me')
      const profile = normalizeAuthUser(data.user)
      useAuthStore.getState().setProfile(profile)
      get().setPoints(profile.points_balance)
    } finally {
      set({ isFetching: false })
    }
  },
}))
