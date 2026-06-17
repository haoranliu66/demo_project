export type TrackingEventType =
  | 'CLICK'
  | 'SCROLL'
  | 'SHARE'
  | 'INVITE_COPY'
  | 'FORM_SUBMIT'

export interface TrackingEvent {
  event_id: string
  event_type: TrackingEventType
  resource_id: string
  timestamp: number
  payload?: Record<string, unknown>
}
