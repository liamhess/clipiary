import { api, type Permissions, type Settings } from "../api";
import { setOverlay, useApp } from "../store/store";
import { hint } from "../update/update";
import { confirmClear } from "../menus";
import { ArrowDownCircle, Gear, Question, Trash, XCircle } from "./icons";

/** The capture status and the panel's buttons. */
export function Footer() {
  const settings = useApp((s) => s.settings);
  const update = useApp((s) => s.update);
  const overlay = useApp((s) => s.overlay);
  const offer = hint(update);
  const perms = useApp((s) => s.permissions);
  const status = footerStatus(settings, perms);
  const toggle = (kind: "keyboard") => setOverlay(overlay?.kind === kind ? undefined : { kind });
  return (
    <div className="cl-strip flex items-center gap-3 px-0.5 text-[11px] font-medium text-fg-muted">
      <div className="flex min-w-0 items-center gap-1.5" aria-label="Status" title={status.tip}>
        <span className={`size-1.5 shrink-0 rounded-full ${status.ok ? "bg-ready" : "bg-warning"}`} />
        {status.fix ? (
          <button className="truncate hover:text-fg" onClick={status.fix}>
            {status.text}
          </button>
        ) : (
          <span className="truncate">{status.text}</span>
        )}
      </div>
      <div className="ml-auto flex shrink-0 items-center gap-3">
        <FooterButton
          icon={<ArrowDownCircle />}
          label={offer ? "Update Available" : "Updates"}
          title={`Check for Updates (v${update?.current ?? "?"})`}
          className={offer ? "text-accent" : undefined}
          onClick={() => {
            if (overlay?.kind === "update") return setOverlay(undefined);
            setOverlay({ kind: "update" });
            if (!offer) void api.checkUpdate().catch(() => {});
          }}
        />
        <FooterButton icon={<Gear />} label="Settings" title="Settings (⌘,)" onClick={() => void api.openSettings()} />
        <FooterButton icon={<Question />} label="Keyboard" title="Keyboard shortcuts" onClick={() => toggle("keyboard")} />
        <FooterButton icon={<Trash />} label="Clear" title="Clear all History items (except favorites)" onClick={confirmClear} />
        <FooterButton icon={<XCircle />} label="Quit" title="Quit Clipiary" onClick={() => void api.quit()} />
      </div>
    </div>
  );
}

function FooterButton({ icon, label, title, onClick, className }: { icon: React.ReactNode; label: string; title: string; onClick: () => void; className?: string }) {
  return (
    <button title={title} onClick={onClick} className={`flex items-center gap-[3px] hover:text-fg ${className ?? ""}`}>
      {icon}
      <span>{label}</span>
    </button>
  );
}

/** v1's status, in its order: off, Input Monitoring for smart paste, Accessibility (a click grants). */
export function footerStatus(
  s: Settings | undefined,
  p: Permissions | undefined,
): { text: string; ok: boolean; tip?: string; fix?: () => void } {
  const monitoring = s?.clipboardMonitoringEnabled ?? true;
  const cos = s?.copyOnSelectEnabled ?? false;
  const ax = p?.accessibility ?? true;
  if (p?.otherInstance)
    return {
      text: "Another Clipiary Is Running",
      ok: false,
      tip: p.hotKeysYielded
        ? "Another Clipiary (version 1, or another build) started first: this one's global shortcuts are off until it quits, as both would answer them"
        : "Another Clipiary (version 1, or another build) is running: both answer the same global shortcuts, so quit one of them",
    };
  if (!monitoring && !cos) return { text: "Clipboard Monitoring Disabled", ok: false };
  if (cos && s?.copyOnSelectSmartPasteEnabled && !(p?.inputMonitoring ?? true))
    return {
      text: "Input Monitoring Required",
      ok: false,
      tip: "Input Monitoring is needed so smart paste can intercept Cmd+V before the target app pastes",
      fix: () => void api.requestInputMonitoring(),
    };
  if (!ax)
    return {
      text: "Accessibility Required",
      ok: false,
      tip: cos ? "Accessibility permissions needed for copy-on-select and direct paste of history elements" : "Accessibility permissions needed for direct paste of history elements",
      fix: () => void api.openAccessibilitySettings(),
    };
  return { text: cos ? "Copy-on-select ready" : "Clipboard Monitoring", ok: true };
}
