export type PostStatus = 'DRAFT' | 'PUBLISHED'

export interface PostResource {
  id: string
  owner_id: string
  title: string
  description?: string
  content_url: string
  thumbnail_url?: string
  req_points: string
  req_group_id: string
  geo_limit_code?: string
  status: PostStatus
  created_at: string
  updated_at?: string
}

export interface PostListResponse {
  items: PostResource[]
  page: number
  page_size: number
}

export interface PostResponse {
  post: PostResource
}

export interface CreatePostRequest {
  title: string
  content_url: string
  description?: string
  thumbnail_url?: string
  req_points: string
  req_group_id: string
  geo_limit_code?: string
}
