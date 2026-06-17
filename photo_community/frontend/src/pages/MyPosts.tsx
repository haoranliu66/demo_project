import { Eye, Upload } from 'lucide-react'
import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { Link } from 'react-router-dom'
import { PostCard } from '../components/PostCard'
import type { ApiError } from '../types/api'
import type {
  PostListResponse,
  PostResource,
  PostResponse,
  PostStatus,
} from '../types/post'
import api from '../utils/request'

type StatusFilter = 'ALL' | PostStatus

const publishErrorTitle = (error: ApiError): string => {
  if (error.code === 40210) {
    return '积分不足'
  }

  if (error.code === 40900) {
    return '当前状态不允许发布'
  }

  if (error.code === 50300) {
    return 'Kafka 或服务暂不可用'
  }

  return '发布失败'
}

export const MyPosts = () => {
  const [posts, setPosts] = useState<PostResource[]>([])
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('ALL')
  const [loading, setLoading] = useState(true)
  const [publishingId, setPublishingId] = useState<string | null>(null)
  const [error, setError] = useState<ApiError | null>(null)

  const fetchPosts = async (status = statusFilter) => {
    setLoading(true)
    setError(null)
    try {
      const statusQuery = status === 'ALL' ? '' : `&status=${status}`
      const data = await api.get<unknown, PostListResponse>(
        `/posts/me?page=1&page_size=20${statusQuery}`,
      )
      setPosts(data.items ?? [])
    } catch (caught) {
      setError(caught as ApiError)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void fetchPosts()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleStatusChange = (status: StatusFilter) => {
    setStatusFilter(status)
    void fetchPosts(status)
  }

  const publishPost = async (postId: string) => {
    setPublishingId(postId)
    setError(null)
    try {
      await api.post<unknown, PostResponse>(`/posts/${postId}/publish`)
      toast.success('发布成功。发布会异步扣除 1000，即 10.00 分。')
      await fetchPosts()
    } catch (caught) {
      setError(caught as ApiError)
    } finally {
      setPublishingId(null)
    }
  }

  return (
    <main className="page">
      <section className="page-heading row-heading">
        <div>
          <h1>我的作品</h1>
          <p>草稿可以在这里单独发布；发布会异步扣除 1000，即 10.00 分。</p>
        </div>
        <button
          type="button"
          className="inline-button"
          disabled={loading}
          onClick={() => void fetchPosts()}
        >
          刷新列表
        </button>
      </section>
      <section className="filter-row" aria-label="作品状态筛选">
        {(['ALL', 'DRAFT', 'PUBLISHED'] as StatusFilter[]).map((status) => (
          <button
            key={status}
            type="button"
            className={statusFilter === status ? 'segmented active' : 'segmented'}
            onClick={() => handleStatusChange(status)}
          >
            {status === 'ALL' ? '全部' : status}
          </button>
        ))}
      </section>
      {error ? (
        <div className="error-alert">
          <strong>{publishErrorTitle(error)}</strong>
          <span>{error.msg}</span>
          <code>
            code: {error.code}
            {error.trace_id ? `, trace_id: ${error.trace_id}` : ''}
          </code>
        </div>
      ) : null}
      {loading ? (
        <p className="state-line">加载中...</p>
      ) : posts.length === 0 ? (
        <p className="state-line">暂无作品</p>
      ) : (
        <section className="post-grid">
          {posts.map((post) => (
            <PostCard
              key={post.id}
              post={post}
              actions={
                <div className="action-row">
                  {post.status === 'DRAFT' ? (
                    <button
                      type="button"
                      className="inline-button"
                      disabled={publishingId === post.id}
                      onClick={() => void publishPost(post.id)}
                    >
                      <Upload size={16} aria-hidden="true" />
                      <span>{publishingId === post.id ? '发布中...' : '发布'}</span>
                    </button>
                  ) : null}
                  {post.status === 'PUBLISHED' ? (
                    <Link className="inline-button" to={`/posts/${post.id}`}>
                      <Eye size={16} aria-hidden="true" />
                      <span>查看详情</span>
                    </Link>
                  ) : null}
                </div>
              }
            />
          ))}
        </section>
      )}
    </main>
  )
}
