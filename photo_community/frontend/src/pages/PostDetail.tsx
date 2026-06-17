import { Share2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { useParams } from 'react-router-dom'
import { useEconomyStore } from '../stores/useEconomyStore'
import type { ApiError } from '../types/api'
import type { PostResource, PostResponse } from '../types/post'
import { formatDateTime, formatPoints } from '../utils/formatters'
import api from '../utils/request'
import { tracker } from '../utils/tracker'

const errorStateText: Record<number, string> = {
  40210: '积分不足',
  40310: '地域受限',
  40312: '圈子权限不足',
  40400: '作品不存在或尚未公开',
}

export const PostDetail = () => {
  const { postId } = useParams()
  const fetchCurrentBalance = useEconomyStore(
    (state) => state.fetchCurrentBalance,
  )
  const [post, setPost] = useState<PostResource | null>(null)
  const [loading, setLoading] = useState(true)
  const [errorText, setErrorText] = useState('')

  useEffect(() => {
    const fetchPost = async () => {
      if (!postId) {
        setErrorText('作品不存在或尚未公开')
        setLoading(false)
        return
      }

      try {
        const data = await api.get<unknown, PostResponse>(`/posts/${postId}`)
        setPost(data.post)
        if (data.post.req_points !== '0') {
          window.setTimeout(() => {
            void fetchCurrentBalance()
          }, 1500)
        }
      } catch (error) {
        const apiError = error as ApiError
        setErrorText(errorStateText[apiError.code] ?? apiError.msg ?? '请求失败')
      } finally {
        setLoading(false)
      }
    }

    void fetchPost()
  }, [fetchCurrentBalance, postId])

  const handleShare = async () => {
    if (!post) {
      return
    }

    await navigator.clipboard.writeText(window.location.href)
    tracker.track('SHARE', post.id, { source: 'post_detail' })
    toast.success('分享链接已复制')
  }

  if (loading) {
    return (
      <main className="page">
        <p className="state-line">加载中...</p>
      </main>
    )
  }

  if (!post) {
    return (
      <main className="page">
        <section className="empty-state">
          <h1>{errorText || '作品不可见'}</h1>
        </section>
      </main>
    )
  }

  return (
    <main className="page detail-page">
      <section className="detail-media">
        <img src={post.content_url} alt={post.title} />
      </section>
      <section className="detail-info">
        <div className="post-title-row">
          <h1>{post.title}</h1>
          <span className={`status status-${post.status.toLowerCase()}`}>
            {post.status}
          </span>
        </div>
        {post.req_points !== '0' ? (
          <p className="notice">
            访问该作品可能扣除 {formatPoints(post.req_points)} 分，积分结算中。
          </p>
        ) : null}
        <p>{post.description || '暂无描述'}</p>
        <dl className="meta-grid detail-meta">
          <div>
            <dt>作品 ID</dt>
            <dd>{post.id}</dd>
          </div>
          <div>
            <dt>作者</dt>
            <dd>{post.owner_id}</dd>
          </div>
          <div>
            <dt>访问积分</dt>
            <dd>{formatPoints(post.req_points)}</dd>
          </div>
          <div>
            <dt>圈子</dt>
            <dd>{post.req_group_id}</dd>
          </div>
          <div>
            <dt>地域</dt>
            <dd>{post.geo_limit_code || '不限'}</dd>
          </div>
          <div>
            <dt>创建时间</dt>
            <dd>{formatDateTime(post.created_at)}</dd>
          </div>
        </dl>
        <button type="button" className="inline-button" onClick={handleShare}>
          <Share2 size={16} aria-hidden="true" />
          <span>分享</span>
        </button>
      </section>
    </main>
  )
}
