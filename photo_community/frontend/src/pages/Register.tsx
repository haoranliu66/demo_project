import type { FormEvent } from 'react'
import { useState } from 'react'
import toast from 'react-hot-toast'
import { AlertCircle, CheckCircle } from 'lucide-react'
import { Link, useNavigate } from 'react-router-dom'
import type { ApiError } from '../types/api'
import type { RegisterResponse } from '../types/auth'
import api, { setUserGeo } from '../utils/request'

const LAST_REGISTERED_USERNAME = 'photo-community-last-registered-username'
const LAST_TEST_PASSWORD = 'photo-community-last-test-password'

export const Register = () => {
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [registeredGeo, setRegisteredGeo] = useState('CN-SH')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)
  const [successMessage, setSuccessMessage] = useState('')

  const fillTestUser = () => {
    const timestamp = Date.now()
    setUsername(`user_${timestamp}`)
    setPassword('123456')
    setRegisteredGeo('CN-SH')
    setUserGeo('CN-SH')
    setError(null)
    setSuccessMessage('')
  }

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    setSuccessMessage('')

    try {
      await api.post<unknown, RegisterResponse>('/auth/register', {
        username,
        password,
      })
      sessionStorage.setItem(LAST_REGISTERED_USERNAME, username)
      sessionStorage.setItem(LAST_TEST_PASSWORD, password)
      setUserGeo(registeredGeo)
      setSuccessMessage('注册成功，请登录')
      toast.success('注册成功，请登录')
      window.setTimeout(() => navigate('/login'), 300)
    } catch (caught) {
      setError(caught as ApiError)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="auth-page">
      <section className="auth-panel">
        <div className="row-heading compact">
          <div>
            <h1>注册</h1>
            <p>用于浏览器人工联调。</p>
          </div>
          <button type="button" className="inline-button" onClick={fillTestUser}>
            生成测试用户
          </button>
        </div>

        {successMessage ? (
          <div className="success-alert">
            <CheckCircle size={18} aria-hidden="true" />
            <strong>{successMessage}</strong>
          </div>
        ) : null}

        {error ? (
          <div className="error-alert">
            <AlertCircle size={18} aria-hidden="true" />
            <strong>注册失败</strong>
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
              maxLength={32}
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
              maxLength={72}
              autoComplete="new-password"
            />
          </label>
          <label>
            registered_geo
            <select
              value={registeredGeo}
              onChange={(event) => setRegisteredGeo(event.target.value)}
            >
              <option value="CN-SH">CN-SH</option>
              <option value="CN-BJ">CN-BJ</option>
              <option value="CN-GD">CN-GD</option>
            </select>
            <span className="helper-text">
              当前后端注册接口只接收 username/password；这里同步写入 X-User-Geo 测试值。
            </span>
          </label>
          <button type="submit" disabled={submitting}>
            {submitting ? '注册中...' : '注册'}
          </button>
        </form>
        <p>
          已有账号？<Link to="/login">登录</Link>
        </p>
      </section>
    </main>
  )
}

export { LAST_REGISTERED_USERNAME, LAST_TEST_PASSWORD }
