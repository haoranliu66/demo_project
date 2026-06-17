import { RefreshCw } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuthStore } from '../stores/useAuthStore'
import { useEconomyStore } from '../stores/useEconomyStore'
import type { ApiError } from '../types/api'
import { formatPoints } from '../utils/formatters'
import { getDeviceId, getUserGeo } from '../utils/request'

export const Dashboard = () => {
  const profile = useAuthStore((state) => state.profile)
  const pointsInCents = useEconomyStore((state) => state.pointsInCents)
  const isFetching = useEconomyStore((state) => state.isFetching)
  const fetchCurrentBalance = useEconomyStore(
    (state) => state.fetchCurrentBalance,
  )
  const [error, setError] = useState<ApiError | null>(null)

  const refreshProfile = async () => {
    setError(null)
    try {
      await fetchCurrentBalance()
    } catch (caught) {
      setError(caught as ApiError)
    }
  }

  return (
    <main className="page">
      <section className="page-heading">
        <h1>Dashboard</h1>
        <p>当前账号：{profile?.username ?? '-'}</p>
      </section>
      {error ? (
        <div className="error-alert">
          <strong>刷新当前用户信息失败</strong>
          <span>{error.msg}</span>
          <code>
            code: {error.code}
            {error.trace_id ? `, trace_id: ${error.trace_id}` : ''}
          </code>
        </div>
      ) : null}
      <section className="summary-grid">
        <div className="summary-item">
          <span>username</span>
          <strong>{profile?.username ?? '-'}</strong>
        </div>
        <div className="summary-item">
          <span>user_id</span>
          <strong>{profile?.user_id ?? '-'}</strong>
        </div>
        <div className="summary-item">
          <span>points_balance</span>
          <strong>{formatPoints(profile?.points_balance ?? pointsInCents)}</strong>
        </div>
        <div className="summary-item">
          <span>当前 X-User-Geo</span>
          <strong>{getUserGeo()}</strong>
        </div>
        <div className="summary-item">
          <span>当前 X-Device-ID</span>
          <strong className="mono-value">{getDeviceId()}</strong>
        </div>
        <div className="summary-item">
          <span>圈子数量</span>
          <strong>{profile?.group_ids.length ?? 0}</strong>
        </div>
      </section>
      <section className="action-row">
        <button
          type="button"
          className="inline-button"
          disabled={isFetching}
          onClick={() => void refreshProfile()}
        >
          <RefreshCw size={16} aria-hidden="true" />
          <span>{isFetching ? '刷新中...' : '刷新当前用户信息 / 刷新余额'}</span>
        </button>
      </section>
      <section className="action-row">
        <Link className="button-link" to="/posts/new">
          创建作品
        </Link>
        <Link className="button-link secondary" to="/posts/me">
          我的作品
        </Link>
        <Link className="button-link secondary" to="/posts/public">
          公开作品
        </Link>
        <Link className="button-link secondary" to="/dev/manual-test">
          前端联调工具页
        </Link>
      </section>
    </main>
  )
}
