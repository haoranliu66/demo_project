import type { FormEvent } from 'react'
import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { AlertCircle } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useAuthStore } from '../stores/useAuthStore'
import { useEconomyStore } from '../stores/useEconomyStore'
import type { ApiError } from '../types/api'
import type { CurrentUserResponse, LoginResponse } from '../types/auth'
import { normalizeAuthUser } from '../types/auth'
import api from '../utils/request'
import { tracker } from '../utils/tracker'
import { LAST_REGISTERED_USERNAME, LAST_TEST_PASSWORD } from './Register'

const getLoginErrorTitle = (error: ApiError): string => {
  if (error.code === 42900) {
    return '请求过于频繁，请稍后再试'
  }

  if (error.code === 40100 || error.code === 40101) {
    return '用户名或密码错误'
  }

  return '登录失败'
}

export const Login = () => {
  const navigate = useNavigate()
  const location = useLocation()
  const login = useAuthStore((state) => state.login)
  const setPoints = useEconomyStore((state) => state.setPoints)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('123456')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)

  useEffect(() => {
    const lastUsername = sessionStorage.getItem(LAST_REGISTERED_USERNAME)
    const lastPassword = sessionStorage.getItem(LAST_TEST_PASSWORD)
    if (lastUsername) {
      setUsername(lastUsername)
    }
    if (lastPassword) {
      setPassword(lastPassword)
    }
  }, [])

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setSubmitting(true)
    setError(null)

    try {
      const loginData = await api.post<unknown, LoginResponse>('/auth/login', {
        username,
        password,
      })
      const loginProfile = normalizeAuthUser(loginData.user)

      login(loginData.token, loginProfile)
      setPoints(loginProfile.points_balance)

      try {
        const meData = await api.get<unknown, CurrentUserResponse>('/users/me', {
          skipAuthRedirect: true,
        })
        const profile = normalizeAuthUser(meData.user)
        login(loginData.token, profile)
        setPoints(profile.points_balance)
        void tracker.track('FORM_SUBMIT', profile.user_id)
      } catch (refreshError) {
        console.warn('Refresh current user after login failed', refreshError)
        toast('登录成功，但刷新用户信息失败，可进入 Dashboard 手动刷新')
      }

      toast.success('登录成功')
      const from = (location.state as { from?: { pathname?: string } } | null)?.from
        ?.pathname
      navigate(from || '/dashboard', { replace: true })
    } catch (caught) {
      setError(caught as ApiError)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="auth-page">
      <section className="auth-panel">
        <h1>登录</h1>
        <p>测试密码默认填充为 123456。</p>

        {error ? (
          <div className="error-alert">
            <AlertCircle size={18} aria-hidden="true" />
            <strong>{getLoginErrorTitle(error)}</strong>
            <span>{error.msg}</span>
            <code>
              code: {error.code}
              {error.trace_id ? `, trace_id: ${error.trace_id}` : ''}
            </code>
          </div>
        ) : null}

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
              minLength={6}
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
