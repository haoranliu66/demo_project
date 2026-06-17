import { RefreshCw } from 'lucide-react'
import { useState } from 'react'
import toast from 'react-hot-toast'
import { Link } from 'react-router-dom'
import { useAuthStore } from '../stores/useAuthStore'
import { useEconomyStore } from '../stores/useEconomyStore'
import type { ApiError } from '../types/api'
import { formatPoints } from '../utils/formatters'
import api, { getDeviceId, getUserGeo, setUserGeo } from '../utils/request'
import { LAST_VISITED_POST_ID } from './PostDetail'

interface LimitResult {
  running: boolean
  success: number
  failed: number
  saw429: boolean
  lastError: ApiError | null
}

const emptyResult: LimitResult = {
  running: false,
  success: 0,
  failed: 0,
  saw429: false,
  lastError: null,
}

const geoOptions = ['CN-SH', 'CN-BJ', 'CN-GD']

const newEventId = (): string => {
  if (crypto.randomUUID) {
    return crypto.randomUUID()
  }

  return `manual-${Date.now()}-${Math.random().toString(16).slice(2)}`
}

export const ManualTest = () => {
  const token = useAuthStore((state) => state.token)
  const profile = useAuthStore((state) => state.profile)
  const isFetching = useEconomyStore((state) => state.isFetching)
  const fetchCurrentBalance = useEconomyStore(
    (state) => state.fetchCurrentBalance,
  )
  const [geo, setGeo] = useState(getUserGeo())
  const [postId, setPostId] = useState(
    localStorage.getItem(LAST_VISITED_POST_ID) ?? '0',
  )
  const [trackingResult, setTrackingResult] = useState<LimitResult>(emptyResult)
  const [detailResult, setDetailResult] = useState<LimitResult>(emptyResult)
  const [refreshError, setRefreshError] = useState<ApiError | null>(null)

  const updateGeo = (nextGeo: string) => {
    setGeo(nextGeo)
    setUserGeo(nextGeo)
    toast.success(`新请求会携带新的 X-User-Geo: ${nextGeo}`)
  }

  const refreshMe = async () => {
    setRefreshError(null)
    try {
      await fetchCurrentBalance()
      toast.success('/users/me 已刷新')
    } catch (caught) {
      setRefreshError(caught as ApiError)
    }
  }

  const runTrackingLimit = async () => {
    setTrackingResult({ ...emptyResult, running: true })
    let success = 0
    let failed = 0
    let saw429 = false
    let lastError: ApiError | null = null

    for (let index = 0; index < 65; index += 1) {
      try {
        await api.post(
          '/tracking/events',
          {
            events: [
              {
                event_id: newEventId(),
                event_type: 'CLICK',
                resource_id: postId || '0',
                timestamp: Date.now(),
              },
            ],
          },
          { silentErrors: true },
        )
        success += 1
      } catch (caught) {
        const error = caught as ApiError
        failed += 1
        saw429 = saw429 || error.code === 42900
        lastError = error
      }

      setTrackingResult({ running: true, success, failed, saw429, lastError })
    }

    setTrackingResult({ running: false, success, failed, saw429, lastError })
  }

  const runDetailLimit = async () => {
    setDetailResult({ ...emptyResult, running: true })
    let success = 0
    let failed = 0
    let saw429 = false
    let lastError: ApiError | null = null

    for (let index = 0; index < 130; index += 1) {
      try {
        await api.get(`/posts/${postId}`, { silentErrors: true })
        success += 1
      } catch (caught) {
        const error = caught as ApiError
        failed += 1
        saw429 = saw429 || error.code === 42900
        lastError = error
      }

      setDetailResult({ running: true, success, failed, saw429, lastError })
    }

    setDetailResult({ running: false, success, failed, saw429, lastError })
  }

  return (
    <main className="page">
      <section className="page-heading">
        <h1>仅开发测试使用</h1>
        <p>手工联调 Auth、Header、余额刷新、tracking 和限流。</p>
      </section>

      {refreshError ? (
        <div className="error-alert">
          <strong>/users/me 刷新失败</strong>
          <span>{refreshError.msg}</span>
          <code>
            code: {refreshError.code}
            {refreshError.trace_id ? `, trace_id: ${refreshError.trace_id}` : ''}
          </code>
        </div>
      ) : null}

      <section className="summary-grid">
        <div className="summary-item">
          <span>API Base URL</span>
          <strong className="mono-value">
            {import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8081/api/v1'}
          </strong>
        </div>
        <div className="summary-item">
          <span>token</span>
          <strong>{token ? '存在' : '不存在'}</strong>
        </div>
        <div className="summary-item">
          <span>user_id</span>
          <strong>{profile?.user_id ?? '-'}</strong>
        </div>
        <div className="summary-item">
          <span>username</span>
          <strong>{profile?.username ?? '-'}</strong>
        </div>
        <div className="summary-item">
          <span>points_balance</span>
          <strong>{formatPoints(profile?.points_balance ?? '0')}</strong>
        </div>
        <div className="summary-item">
          <span>X-User-Geo</span>
          <select value={geo} onChange={(event) => updateGeo(event.target.value)}>
            {geoOptions.map((option) => (
              <option key={option} value={option}>
                {option}
              </option>
            ))}
          </select>
        </div>
        <div className="summary-item">
          <span>X-Device-ID</span>
          <strong className="mono-value">{getDeviceId()}</strong>
        </div>
      </section>

      <section className="action-row">
        <button
          type="button"
          className="inline-button"
          disabled={isFetching}
          onClick={() => void refreshMe()}
        >
          <RefreshCw size={16} aria-hidden="true" />
          <span>{isFetching ? '刷新中...' : '刷新 /users/me'}</span>
        </button>
        <Link className="button-link secondary" to="/posts/new">
          打开创建作品页
        </Link>
        <Link className="button-link secondary" to="/posts/me">
          打开我的作品页
        </Link>
        <Link className="button-link secondary" to="/posts/public">
          打开公开作品页
        </Link>
      </section>

      <section className="manual-panel">
        <label>
          post_id
          <input
            value={postId}
            onChange={(event) => setPostId(event.target.value)}
            placeholder="0"
          />
        </label>
        <div className="action-row">
          <button
            type="button"
            disabled={trackingResult.running}
            onClick={() => void runTrackingLimit()}
          >
            限流测试：连续请求 tracking/events
          </button>
          <button
            type="button"
            disabled={detailResult.running || !postId || postId === '0'}
            onClick={() => void runDetailLimit()}
          >
            限流测试：连续请求作品详情
          </button>
        </div>
        <ResultBlock title="tracking/events 65 次" result={trackingResult} />
        <ResultBlock title="作品详情 130 次" result={detailResult} />
      </section>
    </main>
  )
}

const ResultBlock = ({
  title,
  result,
}: {
  title: string
  result: LimitResult
}) => (
  <div className="result-block">
    <strong>{title}</strong>
    <span>状态：{result.running ? '运行中' : '空闲/完成'}</span>
    <span>成功：{result.success}</span>
    <span>失败：{result.failed}</span>
    <span>是否出现 42900：{result.saw429 ? '是' : '否'}</span>
    <code>
      last_error: {result.lastError?.code ?? '-'} / {result.lastError?.msg ?? '-'}
      {result.lastError?.trace_id
        ? ` / trace_id: ${result.lastError.trace_id}`
        : ''}
    </code>
  </div>
)
