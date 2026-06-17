import { useEffect, useState } from 'react'
import { PostCard } from '../components/PostCard'
import type { PostListResponse, PostResource } from '../types/post'
import api from '../utils/request'

export const PublicPosts = () => {
  const [posts, setPosts] = useState<PostResource[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const fetchPosts = async () => {
      try {
        const data = await api.get<unknown, PostListResponse>(
          '/posts/public?page=1&page_size=20',
        )
        setPosts(data.items ?? [])
      } finally {
        setLoading(false)
      }
    }

    void fetchPosts()
  }, [])

  return (
    <main className="page">
      <section className="page-heading">
        <h1>公开作品</h1>
        <p>公开发布的摄影作品列表。</p>
      </section>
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
