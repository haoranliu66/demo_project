export interface ApiResponse<T> {
  code: number
  msg: string
  data: T
  trace_id: string
}

export interface ApiError {
  code: number
  msg: string
  trace_id?: string
  status?: number
}
