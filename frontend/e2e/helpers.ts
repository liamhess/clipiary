import type { Page } from "./fixtures";

/** Calls the backend like the frontend does (resetting what earlier tests left on this worker's backend). */
export async function backend(page: Page, method: string, ...args: unknown[]) {
  return page.evaluate(
    ([m, a]) => new Promise((resolve, reject) => {
      const ws = new WebSocket(`ws://${location.host}/cl-ws`);
      ws.onopen = () => ws.send(JSON.stringify({ id: 1, method: m, args: a }));
      ws.onmessage = (e) => {
        const msg = JSON.parse(e.data);
        if (msg.id !== 1) return;
        ws.close();
        if (msg.error) reject(new Error(msg.error));
        else resolve(msg.result);
      };
    }),
    [method, args] as const,
  );
}
