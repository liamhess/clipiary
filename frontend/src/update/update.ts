/**
 * The update overlay's pure helpers: when the hint shows, what the overlay
 * says, where release-note links go. Go decides what's offered
 * (internal/update); this only presents it.
 */
import type { UpdateStatus } from "../api";

/** The offer for the footer's "Update Available": a new version not skipped. */
export function hint(s: UpdateStatus | undefined) {
  const o = s?.offer;
  if (!o || o.version === s.skipped) return undefined;
  return o;
}

/**
 * The version the overlay should open by itself for, if any: a new offer
 * not skipped and not announced before (Go answers announceUpdate true once
 * per version), while the panel is open and nothing else is in front.
 */
export function announcement(s: UpdateStatus | undefined, ui: { open: boolean; overlay?: { kind: string } }): string | undefined {
  const o = hint(s);
  if (!o || o.version === s?.announced || s?.installing || !ui.open) return undefined;
  if (ui.overlay && ui.overlay.kind !== "update") return undefined;
  return o.version;
}

/** The overlay's state line. */
export function summary(s: UpdateStatus | undefined): string {
  if (!s) return "";
  if (s.installing) return phaseText(s.installing, s.progress);
  if (s.checking) return "Checking for updates…";
  if (s.offer) return `Clipiary ${s.offer.version} is available — you have ${s.current}.`;
  if (s.error) return "";
  if (!s.released) return `${s.current} is a development build: it isn't updated.`;
  if (s.lastCheck) return `Clipiary ${s.current} is up to date.`;
  return "";
}

export function phaseText(phase: NonNullable<UpdateStatus["installing"]>, progress = 0): string {
  switch (phase) {
    case "download":
      return `Downloading… ${Math.floor(progress * 100)}%`;
    case "verify":
      return "Verifying the download…";
    case "install":
      return "Installing…";
    case "restart":
      return "Restarting…";
  }
}

export function megabytes(bytes: number): string {
  return bytes > 0 ? `${(bytes / 1e6).toFixed(0)} MB` : "";
}

const repo = "https://github.com/liamhess/clipiary";

/**
 * A release-notes link as the browser should open it, or undefined if it
 * shouldn't be a link: relative links point into the repository at the
 * released version, anchors to its README; only http(s) leaves the app.
 */
export function resolveLink(href: string, version: string): string | undefined {
  const h = href.trim();
  if (!h) return undefined;
  if (/^https?:\/\//i.test(h)) return h;
  // another scheme (javascript:, file:, mailto:…) is never followed
  if (/^[a-z][a-z0-9+.-]*:/i.test(h) || h.startsWith("//")) return undefined;
  const ref = `v${version}`;
  if (h.startsWith("#")) return `${repo}/blob/${ref}/README.md${h}`;
  const path = h.replace(/^\.?\//, "");
  return `${repo}/blob/${ref}/${path}`;
}
