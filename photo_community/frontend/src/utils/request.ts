import axios, {
  AxiosError,
  AxiosHeaders,
  type InternalAxiosRequestConfig,
} from 'axios'
import toast from 'react-hot-toast'
import type { ApiError, ApiResponse } from '../types/api'
import { useAuthStore } from '../stores/useAuthStore'

declare module 'axios' {
  export interface AxiosRequestConfig {
    skipAuthRedirect?: boolean
    silentErrors?: boolean
  }
}

const DEVICE_ID_KEY = 'photo-community-device-id'
const USER_GEO_KEY = 'photo-community-user-geo'
const STANDARD_SUCCESS_CODE = 20000
const LEGACY_SUCCESS_CODE = 0

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8081/api/v1',
  timeout: 10000,
})

const generateUUID = (): string => {
  if (crypto.randomUUID) {
    return crypto.randomUUID()
  }

  return `web-${Date.now()}-${Math.random().toString(16).slice(2)}`
}

export const getDeviceId = (): string => {
  const existing = localStorage.getItem(DEVICE_ID_KEY)
  if (existing) {
    return existing
  }

  const deviceId = generateUUID()
  localStorage.setItem(DEVICE_ID_KEY, deviceId)
  return deviceId
}

export const getUserGeo = (): string => {
  const saved = localStorage.getItem(USER_GEO_KEY)
  if (saved) {
    return saved
  }

  return import.meta.env.VITE_DEFAULT_USER_GEO ?? 'CN-SH'
}

export const setUserGeo = (geo: string): void => {
  localStorage.setItem(USER_GEO_KEY, geo)
}

const allowLegacySuccessCode =
  import.meta.env.VITE_ALLOW_LEGACY_SUCCESS_CODE === 'true'

const isSuccessCode = (code: number): boolean => {
  if (code === STANDARD_SUCCESS_CODE) {
    return true
  }

  // Compatibility only for old backend responses that returned code: 0.
  // Remove after all successful business responses are standardized to 20000.
  return allowLegacySuccessCode && code === LEGACY_SUCCESS_CODE
}

const errorMessages: Record<number, string> = {
  40001: '请求参数错误',
  40100: '登录状态已失效，请重新登录',
  40101: '用户名或密码错误',
  40210: '积分不足，请先获取积分',
  40300: '访问被拒绝',
  40310: '该作品不在当前地域可见',
  40312: '您需要加入特定摄影圈子才能查看',
  40400: '作品不存在或尚未公开',
  40900: '当前状态不允许该操作',
  40901: '用户名已存在',
  42900: '请求过于频繁，请稍后再试',
  50300: '服务暂不可用，可能是 Kafka 或 Worker 暂不可用',
  50000: '服务端错误',
}

const buildApiError = (
  code: number,
  msg: string,
  trace_id?: string,
  status?: number,
): ApiError => ({ code, msg, trace_id, status })

type InterceptorApiResponse = Partial<ApiResponse<unknown>> & {
  data?: unknown
}

const handleApiError = (
  error: ApiError,
  options?: { silentErrors?: boolean; skipAuthRedirect?: boolean },
): void => {
  const message = errorMessages[error.code] ?? error.msg ?? '请求失败'
  if (!options?.silentErrors) {
    toast.error(message)
  }
  console.warn('API request failed', error)

  if (error.code === 40100 && !options?.skipAuthRedirect) {
    useAuthStore.getState().logout()
    if (window.location.pathname !== '/login') {
      window.location.assign('/login')
    }
  }
}

api.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const headers = AxiosHeaders.from(config.headers)
  const { token } = useAuthStore.getState()

  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  headers.set('X-Device-ID', getDeviceId())
  headers.set('X-User-Geo', getUserGeo())
  config.headers = headers

  return config
})

api.interceptors.response.use(
  (response) => {
    const body = response.data as InterceptorApiResponse | undefined

    if (!body || typeof body.code !== 'number') {
      const apiError = buildApiError(
        50000,
        '后端响应缺少业务 code',
        undefined,
        response.status,
      )
      handleApiError(apiError, {
        silentErrors: response.config.silentErrors,
        skipAuthRedirect: response.config.skipAuthRedirect,
      })
      return Promise.reject(apiError)
    }

    if (isSuccessCode(body.code)) {
      return body.data as never
    }

    const apiError = buildApiError(
      body.code,
      body.msg ?? '请求失败',
      body.trace_id,
      response.status,
    )
    handleApiError(apiError, {
      silentErrors: response.config.silentErrors,
      skipAuthRedirect: response.config.skipAuthRedirect,
    })
    return Promise.reject(apiError)
  },
  (error: AxiosError<ApiResponse<unknown>>) => {
    const body = error.response?.data
    const status = error.response?.status
    const code =
      typeof body?.code === 'number' ? body.code : status === 401 ? 40100 : 50000
    const msg = body?.msg ?? error.message ?? '请求失败'
    const apiError = buildApiError(code, msg, body?.trace_id, status)

    handleApiError(apiError, {
      silentErrors: error.config?.silentErrors,
      skipAuthRedirect: error.config?.skipAuthRedirect,
    })
    return Promise.reject(apiError)
  },
)

export default api
