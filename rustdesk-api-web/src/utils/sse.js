import { pinia } from '@/store'
import { useUserStore } from '@/store/user'
import { getToken } from '@/utils/auth'

/**
 * Connect to a Server-Sent Events endpoint using fetch so custom auth headers
 * (`api-token`) can be sent without leaking tokens in URL query parameters.
 * Returns a cleanup function that aborts the stream and cancels reconnects.
 */
export function connectSSE(path, onEvent) {
  let closed = false
  let controller = null
  let reconnectTimer = null

  const baseURL = (import.meta.env.VITE_SERVER_API || '').replace(/\/$/, '')
  const url = `${baseURL}${path.startsWith('/') ? path : `/${path}`}`

  const connect = async () => {
    if (closed) return
    controller = new AbortController()
    const userStore = useUserStore(pinia)
    const token = userStore.token || getToken()
    if (!token) return

    try {
      const res = await fetch(url, {
        method: 'GET',
        headers: {
          'api-token': token,
          Accept: 'text/event-stream',
        },
        signal: controller.signal,
      })
      if (!res.ok || !res.body) {
        throw new Error(`SSE HTTP ${res.status}`)
      }

      const reader = res.body.getReader()
      const decoder = new TextDecoder('utf-8')
      let buffer = ''
      let eventName = 'message'
      let dataLines = []

      while (!closed) {
        const { value, done } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })

        let idx
        while ((idx = buffer.indexOf('\n')) !== -1) {
          const rawLine = buffer.slice(0, idx)
          buffer = buffer.slice(idx + 1)
          const line = rawLine.replace(/\r$/, '')

          if (line === '') {
            if (dataLines.length > 0) {
              const payload = dataLines.join('\n')
              try {
                onEvent?.(eventName, JSON.parse(payload))
              } catch {
                onEvent?.(eventName, payload)
              }
            }
            eventName = 'message'
            dataLines = []
          } else if (line.startsWith(':')) {
            // keepalive comment
          } else if (line.startsWith('event:')) {
            eventName = line.slice(6).trim()
          } else if (line.startsWith('data:')) {
            dataLines.push(line.slice(5).trimStart())
          }
        }
      }
    } catch (err) {
      if (closed || err?.name === 'AbortError') return
    }

    if (!closed) {
      reconnectTimer = setTimeout(connect, 5000)
    }
  }

  connect()

  return () => {
    closed = true
    if (reconnectTimer) clearTimeout(reconnectTimer)
    if (controller) controller.abort()
  }
}

/**
 * Subscribe to live hbbs peer online IDs and update list items in place.
 */
export function subscribePeerOnline(getList, onCount) {
  return connectSSE('/admin/my/peer/events', (event, data) => {
    if (event !== 'peers' || !Array.isArray(data?.online_ids)) return
    const onlineSet = new Set(data.online_ids)
    getList()?.forEach((item) => {
      item.hbbs_online = onlineSet.has(item.id)
    })
    onCount?.(data.online_ids.length)
  })
}
