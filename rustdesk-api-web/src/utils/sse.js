import { ref } from 'vue';
import { pinia } from '@/store';
import { useUserStore } from '@/store/user';
import { getToken } from '@/utils/auth';

function backoffDelay(attempt) {
  const base = Math.min(30000, 1000 * 2 ** Math.max(0, attempt));
  const spread = base * 0.3;
  return Math.round(base - spread + Math.random() * spread * 2);
}

/**
 * Connect to a Server-Sent Events endpoint using fetch so custom auth headers
 * (`api-token`) can be sent without leaking tokens in URL query parameters.
 * Returns a cleanup function that aborts the stream and cancels reconnects.
 */
export function connectSSE(path, onEvent, onStatus) {
  let closed = false;
  let controller = null;
  let reconnectTimer = null;
  let attempt = 0;
  let everOpened = false;

  const baseURL = (import.meta.env.VITE_SERVER_API || '').replace(/\/$/, '');
  const url = `${baseURL}${path.startsWith('/') ? path : `/${path}`}`;

  const connect = async () => {
    if (closed) return;
    onStatus?.(everOpened || attempt > 0 ? 'reconnecting' : 'connecting');
    controller = new AbortController();
    const userStore = useUserStore(pinia);
    const token = userStore.token || getToken();
    if (!token) {
      onStatus?.('closed');
      return;
    }

    try {
      const res = await fetch(url, {
        method: 'GET',
        headers: {
          'api-token': token,
          Accept: 'text/event-stream',
        },
        signal: controller.signal,
      });
      if (!res.ok || !res.body) {
        throw new Error(`SSE HTTP ${res.status}`);
      }

      attempt = 0;
      everOpened = true;
      onStatus?.('open');

      const reader = res.body.getReader();
      const decoder = new TextDecoder('utf-8');
      let buffer = '';
      let eventName = 'message';
      let dataLines = [];

      while (!closed) {
        const { value, done } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });

        let idx = buffer.indexOf('\n');
        while (idx !== -1) {
          const rawLine = buffer.slice(0, idx);
          buffer = buffer.slice(idx + 1);
          const line = rawLine.replace(/\r$/, '');

          if (line === '') {
            if (dataLines.length > 0) {
              const payload = dataLines.join('\n');
              try {
                onEvent?.(eventName, JSON.parse(payload));
              } catch {
                onEvent?.(eventName, payload);
              }
            }
            eventName = 'message';
            dataLines = [];
          } else if (line.startsWith(':')) {
            // keepalive comment
          } else if (line.startsWith('event:')) {
            eventName = line.slice(6).trim();
          } else if (line.startsWith('data:')) {
            dataLines.push(line.slice(5).trimStart());
          }
          idx = buffer.indexOf('\n');
        }
      }
    } catch (err) {
      if (closed || err?.name === 'AbortError') return;
    }

    if (!closed) {
      onStatus?.('reconnecting');
      const delay = backoffDelay(attempt);
      attempt += 1;
      reconnectTimer = setTimeout(connect, delay);
    }
  };

  connect();

  return () => {
    closed = true;
    if (reconnectTimer) clearTimeout(reconnectTimer);
    if (controller) controller.abort();
    onStatus?.('closed');
  };
}

/**
 * Subscribe to live hbbs peer online IDs and update list items in place.
 */
export function subscribePeerOnline(getList, onCount) {
  return connectSSE('/admin/my/peer/events', (event, data) => {
    if (event !== 'peers' || !Array.isArray(data?.online_ids)) return;
    const onlineSet = new Set(data.online_ids);
    getList()?.forEach((item) => {
      item.hbbs_online = onlineSet.has(item.id);
    });
    onCount?.(data.online_ids.length);
  });
}

// Shared reactive SSE state so Header and Dashboard share a single stream per tab.
export const liveStatus = ref('closed');
export const liveOnlineCount = ref(null);
let sharedStop = null;
let sharedRefs = 0;

export function retainLiveStream() {
  sharedRefs += 1;
  if (!sharedStop) {
    sharedStop = connectSSE(
      '/admin/my/peer/events',
      (event, data) => {
        if (event === 'peers' && Array.isArray(data?.online_ids)) {
          liveOnlineCount.value = data.online_ids.length;
        }
      },
      (status) => {
        liveStatus.value = status;
      },
    );
  }
  return () => {
    sharedRefs = Math.max(0, sharedRefs - 1);
    if (sharedRefs === 0 && sharedStop) {
      sharedStop();
      sharedStop = null;
    }
  };
}
