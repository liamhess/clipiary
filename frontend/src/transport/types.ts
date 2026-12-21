/**
 * How the frontend reaches the Go backend: Wails' IPC in the app, a
 * WebSocket to the headless backend in the browser (E2E, development). Both
 * call internal/app.App's exported methods by name and deliver its events.
 */
export interface Transport {
  call<T>(method: string, ...args: unknown[]): Promise<T>;
  /** Subscribes to an event; returns the unsubscribe. */
  on<T>(event: string, cb: (data: T) => void): () => void;
}
