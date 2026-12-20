import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./theme.css";
import { App } from "./App";
import { createTransport } from "./transport";
import { connect, useApp } from "./store/store";

const root = createRoot(document.getElementById("root")!);

void (async () => {
  await connect(await createTransport());
  // tests and development: the state, to assert on meaning rather than pixels
  if (import.meta.env.MODE !== "production") {
    (window as unknown as { __cl: unknown }).__cl = { state: () => useApp.getState() };
  }
  root.render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
})();
