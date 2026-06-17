import { RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'
import { PostCard } from '../components/PostCard'
import type { ApiError } from '../types/api'
import type { PostListResponse, PostResource } from '../types/post'
import api from '../utils/request'

export const PublicPosts = () => {
  const [posts, setPosts] = useState<PostResource[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<ApiError | null>(null)

  const fetchPosts = async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await api.get<unknown, PostListResponse>(
        '/posts/public?page=1&page_size=20',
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
  }, [])

  return (
    <main className="page">
      <section className="page-heading row-heading">
        <div>
          <h1>公开作品</h1>
          <p>公开发布的摄影作品列表。</p>
        </div>
        <button
          type="button"
          className="inline-button"
          disabled={loading}
          onClick={() => void fetchPosts()}
        >
          <RefreshCw size={16} aria-hidden="true" />
          <span>{loading ? '刷新中...' : '刷新'}</span>
        </button>
      </section>
      {error ? (
        <div className="error-alert">
          <strong>公开作品加载失败</strong>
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
        <p className="state-line">暂无公开作品</p>
      ) : (
        <section className="post-grid">
          {posts.map((post) => (
            <PostCard key={post.id} post={post} />
          ))}
        </section>
      )}
    </main>
  )
}
