import type { Transport } from "./types";

/** WebSocket transport to the headless Go backend (tests, browser development). */
export function wsTransport(url: string): Transport {
  let nextId = 1;
  const pending = new Map<number, { resolve: (v: unknown) => void; reject: (e: Error) => void }>();
  const listeners = new Map<string, Set<(data: unknown) => void>>();
  let ws: WebSocket;
  const ready = new Promise<void>((resolve, reject) => {
    ws = new WebSocket(url);
    ws.onopen = () => resolve();
    ws.onerror = () => reject(new Error(`websocket ${url} failed`));
    ws.onmessage = (m) => {
      const msg = JSON.parse(m.data as string) as { id?: number; result?: unknown; error?: string; event?: string; data?: unknown };
      if (msg.event) {
        listeners.get(msg.event)?.forEach((cb) => cb(msg.data));
        return;
      }
      const p = pending.get(msg.id ?? 0);
      if (!p) return;
      pending.delete(msg.id ?? 0);
      if (msg.error) p.reject(new Error(msg.error));
      else p.resolve(msg.result);
    };
  });
  return {
    async call<T>(method: string, ...args: unknown[]): Promise<T> {
      await ready;
      const id = nextId++;
      return new Promise<T>((resolve, reject) => {
        pending.set(id, { resolve: resolve as (v: unknown) => void, reject });
        ws.send(JSON.stringify({ id, method, args }));
      });
    },
    on<T>(event: string, cb: (data: T) => void) {
      let set = listeners.get(event);
      if (!set) listeners.set(event, (set = new Set()));
      const f = cb as (data: unknown) => void;
      set.add(f);
      return () => set.delete(f);
    },
  };
}
