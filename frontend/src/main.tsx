import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./theme.css";
import { App } from "./App";
import { api, setTransport } from "./api";
import { PreviewWindow } from "./components/PreviewWindow";
import { SettingsWindow } from "./settings/Settings";
import { createTransport } from "./transport";
import { installScrollbars } from "./scrollbars";
import { connect, themed, useApp } from "./store/store";

const root = createRoot(document.getElementById("root")!);

// overlay scrollbars, shown while scrolling (v1's)
installScrollbars();

void (async () => {
  // the preview window: the same frontend, only the preview
  if (new URLSearchParams(location.search).get("window") === "preview") {
    const t = await createTransport();
    setTransport(t);
    const info = await api.info();
    await themed(t, !info.headless);
    root.render(<PreviewWindow locale={info.locale} />);
    return;
  }
  await connect(await createTransport());
  // the settings window: the same frontend, only the settings
  if (new URLSearchParams(location.search).get("window") === "settings") {
    root.render(<SettingsWindow />);
    return;
  }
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
