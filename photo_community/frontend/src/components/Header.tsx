import { LogOut } from 'lucide-react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { useAuthStore } from '../stores/useAuthStore'
import { formatPoints } from '../utils/formatters'
import { getUserGeo, setUserGeo } from '../utils/request'

const geoOptions = ['CN-SH', 'CN-BJ', 'CN-GD']

export const Header = () => {
  const navigate = useNavigate()
  const token = useAuthStore((state) => state.token)
  const profile = useAuthStore((state) => state.profile)
  const logout = useAuthStore((state) => state.logout)

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <header className="app-header">
      <Link className="brand" to="/posts/public">
        摄影创作者社区
      </Link>
      <nav className="main-nav" aria-label="主导航">
        <NavLink to="/dashboard">Dashboard</NavLink>
        <NavLink to="/posts/me">我的作品</NavLink>
        <NavLink to="/posts/public">公开作品</NavLink>
        <NavLink to="/posts/new">创建作品</NavLink>
      </nav>
      <div className="header-actions">
        <select
          aria-label="地域"
          defaultValue={getUserGeo()}
          onChange={(event) => setUserGeo(event.target.value)}
        >
          {geoOptions.map((geo) => (
            <option key={geo} value={geo}>
              {geo}
            </option>
          ))}
        </select>
        {token && profile ? (
          <>
            <span className="user-pill">{profile.username}</span>
            <span className="balance">{formatPoints(profile.points_balance)}</span>
            <button type="button" className="icon-button" onClick={handleLogout}>
              <LogOut size={16} aria-hidden="true" />
              <span>退出</span>
            </button>
          </>
        ) : (
          <Link className="button-link" to="/login">
            登录
          </Link>
        )}
      </div>
    </header>
  )
}
