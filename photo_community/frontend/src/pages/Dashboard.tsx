import { Link } from 'react-router-dom'
import { useAuthStore } from '../stores/useAuthStore'
import { useEconomyStore } from '../stores/useEconomyStore'
import { formatPoints } from '../utils/formatters'

export const Dashboard = () => {
  const profile = useAuthStore((state) => state.profile)
  const pointsInCents = useEconomyStore((state) => state.pointsInCents)

  return (
    <main className="page">
      <section className="page-heading">
        <h1>Dashboard</h1>
        <p>当前账号：{profile?.username ?? '-'}</p>
      </section>
      <section className="summary-grid">
        <div className="summary-item">
          <span>积分余额</span>
          <strong>{formatPoints(profile?.points_balance ?? pointsInCents)}</strong>
        </div>
        <div className="summary-item">
          <span>用户 ID</span>
          <strong>{profile?.user_id ?? '-'}</strong>
        </div>
        <div className="summary-item">
          <span>圈子数量</span>
          <strong>{profile?.group_ids.length ?? 0}</strong>
        </div>
      </section>
      <section className="action-row">
        <Link className="button-link" to="/posts/new">
          创建作品
        </Link>
        <Link className="button-link secondary" to="/posts/me">
          查看我的作品
        </Link>
      </section>
    </main>
  )
}
