import type { FormEvent } from 'react'
import { useState } from 'react'
import toast from 'react-hot-toast'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useAuthStore } from '../stores/useAuthStore'
import { useEconomyStore } from '../stores/useEconomyStore'
import type { LoginResponse } from '../types/auth'
import { normalizeAuthUser } from '../types/auth'
import api from '../utils/request'
import { tracker } from '../utils/tracker'

export const Login = () => {
  const navigate = useNavigate()
  const location = useLocation()
  const login = useAuthStore((state) => state.login)
  const setPoints = useEconomyStore((state) => state.setPoints)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setSubmitting(true)
    try {
      const data = await api.post<unknown, LoginResponse>('/auth/login', {
        username,
        password,
      })
      const profile = normalizeAuthUser(data.user)
      login(data.token, profile)
      setPoints(profile.points_balance)
      tracker.track('FORM_SUBMIT', profile.user_id, { form: 'login' })
      toast.success('登录成功')
      const from = (location.state as { from?: { pathname?: string } } | null)?.from
        ?.pathname
      navigate(from || '/dashboard', { replace: true })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="auth-page">
      <section className="auth-panel">
        <h1>登录</h1>
        <form onSubmit={handleSubmit} className="form-stack">
          <label>
            用户名
            <input
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              required
              minLength={3}
              autoComplete="username"
            />
          </label>
          <label>
            密码
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              required
              minLength={8}
              autoComplete="current-password"
            />
          </label>
          <button type="submit" disabled={submitting}>
            {submitting ? '登录中...' : '登录'}
          </button>
        </form>
        <p>
          还没有账号？<Link to="/register">注册</Link>
        </p>
      </section>
    </main>
  )
}
