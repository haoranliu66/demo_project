import { Link } from 'react-router-dom'
import type { PostResource } from '../types/post'
import { formatDateTime, formatPoints } from '../utils/formatters'

interface PostCardProps {
  post: PostResource
  actions?: React.ReactNode
}

export const PostCard = ({ post, actions }: PostCardProps) => {
  const imageUrl = post.thumbnail_url || post.content_url

  return (
    <article className="post-card">
      <Link to={`/posts/${post.id}`} className="post-media">
        {imageUrl ? (
          <img src={imageUrl} alt={post.title} />
        ) : (
          <div className="empty-media">无缩略图</div>
        )}
      </Link>
      <div className="post-body">
        <div className="post-title-row">
          <h3>{post.title}</h3>
          <span className={`status status-${post.status.toLowerCase()}`}>
            {post.status}
          </span>
        </div>
        <p>{post.description || '暂无描述'}</p>
        <dl className="meta-grid">
          <div>
            <dt>post_id</dt>
            <dd>{post.id}</dd>
          </div>
          <div>
            <dt>status</dt>
            <dd>{post.status}</dd>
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
            <dt>created_at</dt>
            <dd>{formatDateTime(post.created_at)}</dd>
          </div>
          <div>
            <dt>content_url</dt>
            <dd>
              <a href={post.content_url} target="_blank" rel="noreferrer">
                打开
              </a>
            </dd>
          </div>
        </dl>
        {actions}
      </div>
    </article>
  )
}
