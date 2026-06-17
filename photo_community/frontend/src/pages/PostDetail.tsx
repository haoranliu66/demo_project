import { RefreshCw, Share2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { useParams } from 'react-router-dom'
import { useEconomyStore } from '../stores/useEconomyStore'
import type { ApiError } from '../types/api'
import type { PostResource, PostResponse } from '../types/post'
import { formatDateTime, formatPoints } from '../utils/formatters'
import api from '../utils/request'
import { tracker } from '../utils/tracker'

const LAST_VISITED_POST_ID = 'photo-community-last-visited-post-id'

interface DetailErrorState {
  title: string
  description: string
  code?: number
  trace_id?: string
}

const detailErrorStates: Record<number, Omit<DetailErrorState, 'code' | 'trace_id'>> = {
  40210: {
    title: '积分不足',
    description: '积分不足，无法访问该作品。',
  },
  40310: {
    title: '地域受限',
    description: '当前地域不可见。可以在顶部切换 X-User-Geo 后重新访问。',
  },
  40312: {
    title: '圈子权限不足',
    description: '需要加入指定摄影圈子。',
  },
  40400: {
    title: '作品不存在或未公开',
    description: '作品不存在、已删除，或尚未公开发布。',
  },
  42900: {
    title: '请求过于频繁',
    description: '请求过于频繁，请稍后再试。',
  },
  50300: {
    title: '服务暂不可用',
    description: '服务暂不可用，可能是 Kafka 或 Worker 暂不可用。',
  },
}

export const PostDetail = () => {
  const { postId } = useParams()
  const fetchCurrentBalance = useEconomyStore(
    (state) => state.fetchCurrentBalance,
  )
  const isFetchingBalance = useEconomyStore((state) => state.isFetching)
  const [post, setPost] = useState<PostResource | null>(null)
  const [loading, setLoading] = useState(true)
  const [sharing, setSharing] = useState(false)
  const [shareHint, setShareHint] = useState('')
  const [errorState, setErrorState] = useState<DetailErrorState | null>(null)

  useEffect(() => {
    const fetchPost = async () => {
      setLoading(true)
      setPost(null)
      setErrorState(null)

      if (!postId) {
        setErrorState({ ...detailErrorStates[40400], code: 40400 })
        setLoading(false)
        return
      }

      try {
        const data = await api.get<unknown, PostResponse>(`/posts/${postId}`)
        setPost(data.post)
        localStorage.setItem(LAST_VISITED_POST_ID, data.post.id)
        if (data.post.req_points !== '0') {
          window.setTimeout(() => {
            void fetchCurrentBalance()
          }, 1000)
        }
      } catch (error) {
        const apiError = error as ApiError
        const fallback = {
          title: '请求失败',
          description: apiError.msg || '作品详情加载失败。',
        }
        const mapped = detailErrorStates[apiError.code] ?? fallback
        setErrorState({
          ...mapped,
          code: apiError.code,
          trace_id: apiError.trace_id,
        })
        console.warn('Post detail load failed', apiError)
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

    setSharing(true)
    setShareHint('')
    try {
      await navigator.clipboard.writeText(window.location.href)
      const flushed = await tracker.track('SHARE', post.id, { immediate: true })
      if (flushed) {
        setShareHint('分享事件已上报或正在上报。')
        toast.success('分享事件已上报或正在上报')
      } else {
        setShareHint('分享事件上报失败，请稍后重试。')
        toast('分享事件上报失败，请稍后重试')
      }
    } catch (error) {
      console.warn('Share action failed', error)
      setShareHint('分享事件上报失败，请稍后重试。')
    } finally {
      setSharing(false)
    }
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
          <h1>{errorState?.title ?? '作品不可见'}</h1>
          <p>{errorState?.description ?? '请稍后重试。'}</p>
          <p className="trace-line">
            code: {errorState?.code ?? '-'}, trace_id: {errorState?.trace_id ?? '-'}
          </p>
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
            访问该作品可能异步扣除 {formatPoints(post.req_points)} 分，扣费由后端 Worker 处理，余额可能稍有延迟。
          </p>
        ) : null}
        <p>{post.description || '暂无描述'}</p>
        <dl className="meta-grid detail-meta">
          <div>
            <dt>title</dt>
            <dd>{post.title}</dd>
          </div>
          <div>
            <dt>description</dt>
            <dd>{post.description || '-'}</dd>
          </div>
          <div>
            <dt>content_url</dt>
            <dd>
              <a href={post.content_url} target="_blank" rel="noreferrer">
                {post.content_url}
              </a>
            </dd>
          </div>
          <div>
            <dt>thumbnail_url</dt>
            <dd>
              {post.thumbnail_url ? (
                <a href={post.thumbnail_url} target="_blank" rel="noreferrer">
                  {post.thumbnail_url}
                </a>
              ) : (
                '-'
              )}
            </dd>
          </div>
          <div>
            <dt>req_points</dt>
            <dd>{formatPoints(post.req_points)}</dd>
          </div>
          <div>
            <dt>geo_limit_code</dt>
            <dd>{post.geo_limit_code || '不限'}</dd>
          </div>
          <div>
            <dt>req_group_id</dt>
            <dd>{post.req_group_id}</dd>
          </div>
          <div>
            <dt>owner_id</dt>
            <dd>{post.owner_id}</dd>
          </div>
          <div>
            <dt>status</dt>
            <dd>{post.status}</dd>
          </div>
          <div>
            <dt>created_at</dt>
            <dd>{formatDateTime(post.created_at)}</dd>
          </div>
        </dl>
        <div className="action-row">
          <button
            type="button"
            className="inline-button"
            disabled={sharing}
            onClick={handleShare}
          >
            <Share2 size={16} aria-hidden="true" />
            <span>{sharing ? '上报中...' : '分享'}</span>
          </button>
          <button
            type="button"
            className="inline-button"
            disabled={isFetchingBalance}
            onClick={() => void fetchCurrentBalance()}
          >
            <RefreshCw size={16} aria-hidden="true" />
            <span>{isFetchingBalance ? '刷新中...' : '刷新余额'}</span>
          </button>
        </div>
        {shareHint ? <p className="state-line">{shareHint}</p> : null}
      </section>
    </main>
  )
}

export { LAST_VISITED_POST_ID }
