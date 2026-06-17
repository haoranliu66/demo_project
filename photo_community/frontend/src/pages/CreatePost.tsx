import type { FormEvent } from 'react'
import { useState } from 'react'
import toast from 'react-hot-toast'
import { useNavigate } from 'react-router-dom'
import type { ApiError } from '../types/api'
import type { CreatePostRequest, PostResponse } from '../types/post'
import api from '../utils/request'
import { tracker } from '../utils/tracker'

type PointsUnit = 'cents' | 'points'

const normalizePoints = (value: string, unit: PointsUnit): string => {
  const cleaned = value.trim()
  if (!cleaned) {
    return '0'
  }

  if (unit === 'cents') {
    const parsed = Number.parseInt(cleaned, 10)
    return Number.isNaN(parsed) || parsed < 0 ? '0' : String(parsed)
  }

  const parsed = Number.parseFloat(cleaned)
  return Number.isNaN(parsed) || parsed < 0 ? '0' : String(Math.round(parsed * 100))
}

export const CreatePost = () => {
  const navigate = useNavigate()
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [contentUrl, setContentUrl] = useState('')
  const [thumbnailUrl, setThumbnailUrl] = useState('')
  const [reqPoints, setReqPoints] = useState('0')
  const [pointsUnit, setPointsUnit] = useState<PointsUnit>('cents')
  const [reqGroupId, setReqGroupId] = useState('0')
  const [geoLimitCode, setGeoLimitCode] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)

  const fillExamplePost = () => {
    const timestamp = Date.now()
    setTitle(`测试作品_${timestamp}`)
    setDescription('用于前后端联调的测试作品')
    setContentUrl(`https://picsum.photos/800/600?random=${timestamp}`)
    setThumbnailUrl(`https://picsum.photos/300/200?random=${timestamp}`)
    setReqPoints('5000')
    setPointsUnit('cents')
    setReqGroupId('0')
    setGeoLimitCode('CN-SH')
    setError(null)
  }

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      const payload: CreatePostRequest = {
        title,
        content_url: contentUrl,
        description: description || undefined,
        thumbnail_url: thumbnailUrl || undefined,
        req_points: normalizePoints(reqPoints, pointsUnit),
        req_group_id: reqGroupId || '0',
        geo_limit_code: geoLimitCode || undefined,
      }

      const data = await api.post<unknown, PostResponse>('/posts', payload)
      void tracker.track('FORM_SUBMIT', data.post.id)
      toast.success('草稿创建成功')
      navigate('/posts/me')
    } catch (caught) {
      setError(caught as ApiError)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="page narrow">
      <section className="page-heading row-heading">
        <div>
          <h1>创建作品</h1>
          <p>提交后会创建 DRAFT，发布需要在“我的作品”中单独操作。</p>
        </div>
        <button type="button" className="inline-button" onClick={fillExamplePost}>
          填充示例作品
        </button>
      </section>
      {error ? (
        <div className="error-alert">
          <strong>创建作品失败</strong>
          <span>{error.msg}</span>
          <code>
            code: {error.code}
            {error.trace_id ? `, trace_id: ${error.trace_id}` : ''}
          </code>
        </div>
      ) : null}
      <form onSubmit={handleSubmit} className="form-stack">
        <label>
          标题
          <input
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            required
          />
        </label>
        <label>
          描述
          <textarea
            value={description}
            onChange={(event) => setDescription(event.target.value)}
            rows={4}
          />
        </label>
        <label>
          内容 URL
          <input
            type="url"
            value={contentUrl}
            onChange={(event) => setContentUrl(event.target.value)}
            required
          />
        </label>
        <label>
          缩略图 URL
          <input
            type="url"
            value={thumbnailUrl}
            onChange={(event) => setThumbnailUrl(event.target.value)}
          />
        </label>
        <div className="inline-fields">
          <label>
            访问积分
            <input
              inputMode="decimal"
              value={reqPoints}
              onChange={(event) => setReqPoints(event.target.value)}
            />
            <span className="helper-text">
              后端接收“分”单位 string；5000 表示 50.00 分。
            </span>
          </label>
          <label>
            单位
            <select
              value={pointsUnit}
              onChange={(event) => setPointsUnit(event.target.value as PointsUnit)}
            >
              <option value="cents">分</option>
              <option value="points">元</option>
            </select>
          </label>
        </div>
        <div className="inline-fields">
          <label>
            圈子 ID
            <input
              value={reqGroupId}
              onChange={(event) => setReqGroupId(event.target.value)}
            />
          </label>
          <label>
            地域限制
            <select
              value={geoLimitCode}
              onChange={(event) => setGeoLimitCode(event.target.value)}
            >
              <option value="">不限</option>
              <option value="CN-SH">CN-SH</option>
              <option value="CN-BJ">CN-BJ</option>
              <option value="CN-GD">CN-GD</option>
            </select>
          </label>
        </div>
        <button type="submit" disabled={submitting}>
          {submitting ? '创建中...' : '创建草稿'}
        </button>
      </form>
    </main>
  )
}
