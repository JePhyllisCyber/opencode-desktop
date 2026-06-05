import type { WSEvent } from './types';

type WSEventHandler = (event: WSEvent) => void;

const WS_URL = `ws://${window.location.hostname}:47891/ws`;

class WebSocketClient {
  private ws: WebSocket | null = null;
  private handlers: Set<WSEventHandler> = new Set();
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private reconnectAttempts = 0;
  private maxReconnectDelay = 30000;
  private subscriptions: Set<string> = new Set();
  private connected = false;

  connect() {
    if (this.ws?.readyState === WebSocket.OPEN) return;

    this.ws = new WebSocket(WS_URL);

    this.ws.onopen = () => {
      console.log('[WS] Connected');
      this.connected = true;
      this.reconnectAttempts = 0;

      // Re-subscribe to sessions
      for (const sessionId of this.subscriptions) {
        this.send({ type: 'subscribe', channel: 'sessions', session_id: sessionId });
      }
    };

    this.ws.onmessage = (event) => {
      try {
        const wsEvent: WSEvent = JSON.parse(event.data);
        this.handlers.forEach((handler) => handler(wsEvent));
      } catch (err) {
        console.error('[WS] Failed to parse message:', err);
      }
    };

    this.ws.onclose = () => {
      console.log('[WS] Disconnected');
      this.connected = false;
      this.scheduleReconnect();
    };

    this.ws.onerror = (err) => {
      console.error('[WS] Error:', err);
      this.ws?.close();
    };
  }

  private scheduleReconnect() {
    if (this.reconnectTimer) return;

    const delay = Math.min(
      1000 * Math.pow(2, this.reconnectAttempts),
      this.maxReconnectDelay
    );
    this.reconnectAttempts++;

    console.log(`[WS] Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`);
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.connect();
    }, delay);
  }

  disconnect() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.ws?.close();
    this.ws = null;
    this.connected = false;
  }

  send(data: Record<string, unknown>) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(data));
    }
  }

  subscribe(sessionId: string) {
    this.subscriptions.add(sessionId);
    this.send({ type: 'subscribe', channel: 'sessions', session_id: sessionId });
  }

  unsubscribe(sessionId: string) {
    this.subscriptions.delete(sessionId);
    this.send({ type: 'unsubscribe', channel: 'sessions', session_id: sessionId });
  }

  onEvent(handler: WSEventHandler): () => void {
    this.handlers.add(handler);
    return () => this.handlers.delete(handler);
  }

  isConnected() {
    return this.connected;
  }
}

// Singleton
export const wsClient = new WebSocketClient();
