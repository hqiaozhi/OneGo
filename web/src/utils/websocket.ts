export type WsStatus = "connecting" | "connected" | "disconnected" | "error";

export interface WsMessage {
  type: "text" | "binary";
  data: string | ArrayBuffer;
}

export interface WsOptions {
  url: string;
  onOpen?: () => void;
  onClose?: () => void;
  onError?: (error: Event) => void;
  onMessage?: (msg: WsMessage) => void;
  reconnectInterval?: number;
  maxReconnectAttempts?: number;
}

class WebSocketManager {
  private ws: WebSocket | null = null;
  private url: string;
  private status: WsStatus = "disconnected";
  private reconnectInterval: number;
  private maxReconnectAttempts: number;
  private reconnectAttempts = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private onOpenCallback?: () => void;
  private onCloseCallback?: () => void;
  private onErrorCallback?: (error: Event) => void;
  private onMessageCallback?: (msg: WsMessage) => void;

  constructor(options: WsOptions) {
    this.url = options.url;
    this.reconnectInterval = options.reconnectInterval || 3000;
    this.maxReconnectAttempts = options.maxReconnectAttempts || 3;
    this.onOpenCallback = options.onOpen;
    this.onCloseCallback = options.onClose;
    this.onErrorCallback = options.onError;
    this.onMessageCallback = options.onMessage;
  }

  getStatus(): WsStatus {
    return this.status;
  }

  connect(): void {
    if (
      this.ws &&
      (this.ws.readyState === WebSocket.CONNECTING ||
        this.ws.readyState === WebSocket.OPEN)
    ) {
      return;
    }

    this.status = "connecting";
    this.ws = new WebSocket(this.url);

    this.ws.binaryType = "arraybuffer";

    this.ws.onopen = () => {
      this.status = "connected";
      this.reconnectAttempts = 0;
      this.onOpenCallback?.();
    };

    this.ws.onclose = () => {
      this.status = "disconnected";
      this.onCloseCallback?.();
      this.attemptReconnect();
    };

    this.ws.onerror = (error) => {
      this.status = "error";
      this.onErrorCallback?.(error);
    };

    this.ws.onmessage = (event) => {
      if (typeof event.data === "string") {
        this.onMessageCallback?.({ type: "text", data: event.data });
      } else if (event.data instanceof ArrayBuffer) {
        this.onMessageCallback?.({ type: "binary", data: event.data });
      }
    };
  }

  private attemptReconnect(): void {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      return;
    }

    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
    }

    this.reconnectTimer = setTimeout(() => {
      this.reconnectAttempts++;
      this.connect();
    }, this.reconnectInterval);
  }

  send(data: string | ArrayBuffer): boolean {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(data);
      return true;
    }
    return false;
  }

  close(): void {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.reconnectAttempts = this.maxReconnectAttempts;

    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    this.status = "disconnected";
  }

  isConnected(): boolean {
    return this.status === "connected";
  }
}

export default WebSocketManager;
