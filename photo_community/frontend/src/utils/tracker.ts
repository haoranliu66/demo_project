import type { ApiError } from '../types/api'
import type { TrackingEvent, TrackingEventType } from '../types/tracking'
import { useAuthStore } from '../stores/useAuthStore'
import api from './request'

interface TrackOptions {
  immediate?: boolean
}

const createEventId = (): string => {
  if (crypto.randomUUID) {
    return crypto.randomUUID()
  }

  return `event-${Date.now()}-${Math.random().toString(16).slice(2)}`
}

class Tracker {
  private buffer: TrackingEvent[] = []
  private timer: ReturnType<typeof setInterval>
  private readonly batchSize = 10

  constructor() {
    this.timer = setInterval(() => {
      void this.flush()
    }, 5000)
  }

  async track(
    eventType: TrackingEventType,
    resourceId: string,
    options?: TrackOptions,
  ): Promise<boolean> {
    const { token } = useAuthStore.getState()
    if (!token) {
      return false
    }

    this.buffer.push({
      event_id: createEventId(),
      event_type: eventType,
      resource_id: resourceId,
      timestamp: Date.now(),
    })

    if (options?.immediate || this.buffer.length >= this.batchSize) {
      return this.flush()
    }

    return true
  }

  async flush(): Promise<boolean> {
    const { token } = useAuthStore.getState()
    if (!token || this.buffer.length === 0) {
      return false
    }

    const events = this.buffer.splice(0, Math.min(this.buffer.length, 100))
    try {
      await api.post('/tracking/events', { events }, { silentErrors: true })
      return true
    } catch (error) {
      const apiError = error as ApiError
      console.warn('Tracking flush failed', {
        code: apiError.code,
        msg: apiError.msg,
        trace_id: apiError.trace_id,
      })
      return false
    }
  }

  stop(): void {
    clearInterval(this.timer)
  }
}

export const tracker = new Tracker()
