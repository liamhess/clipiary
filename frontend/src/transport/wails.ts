import { Call, Events } from "@wailsio/runtime";
import type { Transport } from "./types";

const svc = "github.com/liamhess/clipiary/internal/app.App";

export function wailsTransport(): Transport {
  return {
    call: <T>(method: string, ...args: unknown[]) => Call.ByName(`${svc}.${method}`, ...args) as Promise<T>,
    on: <T>(event: string, cb: (data: T) => void) => Events.On(event, (ev) => cb(ev.data as T)),
  };
}
