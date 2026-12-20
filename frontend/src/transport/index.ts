import type { Transport } from "./types";
import { wsTransport } from "./ws";

export type { Transport } from "./types";

/**
 * Wails IPC inside the app; WebSocket to the headless Go backend when the
 * frontend is served by Vite with VITE_CL_TRANSPORT=ws (E2E, browser development).
 * The Wails runtime is only loaded in the app.
 */
export async function createTransport(): Promise<Transport> {
  if (import.meta.env.VITE_CL_TRANSPORT === "ws") {
    const proto = location.protocol === "https:" ? "wss" : "ws";
    return wsTransport(`${proto}://${location.host}/cl-ws`);
  }
  const { wailsTransport } = await import("./wails");
  return wailsTransport();
}
