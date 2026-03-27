import type { WSEvent } from '../types';

type Listener = (event: WSEvent) => void;

const WS_URL = (import.meta.env.VITE_WS_URL ?? 'ws://localhost:8080') + '/ws';

class WSClient {
  private ws: WebSocket | null = null;
  private listeners: Listener[] = [];
  private reconnectAttempt = 0;

  connect() {
    if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) return;
    this.ws = new WebSocket(WS_URL);

    this.ws.onopen = () => {
      this.reconnectAttempt = 0;
      console.log('[ws] connected');
      this.startPing();
    };

    this.ws.onmessage = (e) => {
      try {
        const ev = JSON.parse(e.data) as WSEvent;
        if ((ev as { type: string }).type === 'pong') return;
        this.listeners.forEach((fn) => fn(ev));
      } catch {
        // ignore malformed frames
      }
    };

    this.ws.onclose = () => {
      const delay = Math.min(1000 * 1.5 ** this.reconnectAttempt, 30000);
      this.reconnectAttempt++;
      console.log(`[ws] disconnected, reconnecting in ${Math.round(delay)}ms`);
      setTimeout(() => this.connect(), delay);
    };
  }

  private pingInterval: ReturnType<typeof setInterval> | null = null;

  private startPing() {
    if (this.pingInterval) clearInterval(this.pingInterval);
    this.pingInterval = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'ping' }));
      }
    }, 20_000);
  }

  subscribe(fn: Listener) {
    this.listeners.push(fn);
    return () => {
      this.listeners = this.listeners.filter((l) => l !== fn);
    };
  }

  destroy() {
    if (this.pingInterval) clearInterval(this.pingInterval);
    this.ws?.close();
  }
}

export const wsClient = new WSClient();
