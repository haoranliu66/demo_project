import type { TrackingEvent, TrackingEventType } from '../types/tracking'
import { useAuthStore } from '../stores/useAuthStore'
import api from './request'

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

  track(
    eventType: TrackingEventType,
    resourceId: string,
    payload?: Record<string, unknown>,
  ): void {
    const { token } = useAuthStore.getState()
    if (!token) {
      return
    }

    this.buffer.push({
      event_id: createEventId(),
      event_type: eventType,
      resource_id: resourceId,
      timestamp: Date.now(),
      payload,
    })

    if (this.buffer.length >= this.batchSize) {
      void this.flush()
    }
  }

  async flush(): Promise<void> {
    const { token } = useAuthStore.getState()
    if (!token || this.buffer.length === 0) {
      return
    }

    const events = this.buffer.splice(0, this.buffer.length)
    try {
      await api.post('/tracking/events', { events })
    } catch {
      this.buffer = [...events, ...this.buffer].slice(0, this.batchSize)
    }
  }

  stop(): void {
    clearInterval(this.timer)
  }
}

export const tracker = new Tracker()
