import { Upload } from 'lucide-react'
import { useEffect, useState } from 'react'
import toast from 'react-hot-toast'
import { PostCard } from '../components/PostCard'
import type { PostListResponse, PostResource, PostResponse } from '../types/post'
import api from '../utils/request'

export const MyPosts = () => {
  const [posts, setPosts] = useState<PostResource[]>([])
  const [loading, setLoading] = useState(true)
  const [publishingId, setPublishingId] = useState<string | null>(null)

  const fetchPosts = async () => {
    setLoading(true)
    try {
      const data = await api.get<unknown, PostListResponse>(
        '/posts/me?page=1&page_size=20',
      )
      setPosts(data.items ?? [])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void fetchPosts()
  }, [])

  const publishPost = async (postId: string) => {
    setPublishingId(postId)
    try {
      const data = await api.post<unknown, PostResponse>(
        `/posts/${postId}/publish`,
      )
      setPosts((current) =>
        current.map((post) => (post.id === postId ? data.post : post)),
      )
      toast.success('发布成功')
    } finally {
      setPublishingId(null)
    }
  }

  return (
    <main className="page">
      <section className="page-heading">
        <h1>我的作品</h1>
        <p>草稿可以在这里单独发布。</p>
      </section>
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
                post.status === 'DRAFT' ? (
                  <button
                    type="button"
                    className="inline-button"
                    disabled={publishingId === post.id}
                    onClick={() => void publishPost(post.id)}
                  >
                    <Upload size={16} aria-hidden="true" />
                    <span>{publishingId === post.id ? '发布中...' : '发布'}</span>
                  </button>
                ) : null
              }
            />
          ))}
        </section>
      )}
    </main>
  )
}
