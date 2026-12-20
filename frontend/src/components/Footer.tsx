import { api } from "../api";
import { setOverlay, useApp } from "../store/store";
import { hint } from "../update/update";
import { ArrowDownCircle, Gear, Question, Trash, XCircle } from "./icons";

/** The capture status and the panel's buttons. */
export function Footer() {
  const settings = useApp((s) => s.settings);
  const update = useApp((s) => s.update);
  const overlay = useApp((s) => s.overlay);
  const offer = hint(update);
  const monitoring = settings?.clipboardMonitoringEnabled ?? true;
  const copyOnSelect = settings?.copyOnSelectEnabled ?? false;
  const trusted = useApp((s) => s.permissions?.accessibility ?? true);
  // v1's order; Input Monitoring comes with smart paste (phase 5)
  const status =
    !monitoring && !copyOnSelect
      ? { text: "Clipboard Monitoring Disabled", ok: false }
      : !trusted
        ? {
            text: "Accessibility Required",
            ok: false,
            tip: copyOnSelect ? "Accessibility permissions needed for copy-on-select and direct paste of history elements" : "Accessibility permissions needed for direct paste of history elements",
          }
        : { text: copyOnSelect ? "Copy-on-select ready" : "Clipboard Monitoring", ok: true };
  const toggle = (kind: "update" | "keyboard" | "confirmClear") => setOverlay(overlay?.kind === kind ? undefined : { kind });
  return (
    <div className="flex items-center gap-3 px-0.5 text-[11px] font-medium text-fg-muted">
      <div className="flex min-w-0 items-center gap-1.5" aria-label="Status" title={"tip" in status ? status.tip : undefined}>
        <span className={`size-1.5 shrink-0 rounded-full ${status.ok ? "bg-ready" : "bg-warning"}`} />
        <span className="truncate">{status.text}</span>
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
        <FooterButton icon={<Gear />} label="Settings" title="Settings (⌘,)" onClick={() => {}} />
        <FooterButton icon={<Question />} label="Keyboard" title="Keyboard shortcuts" onClick={() => toggle("keyboard")} />
        <FooterButton icon={<Trash />} label="Clear" title="Clear all History items (except favorites)" onClick={() => toggle("confirmClear")} />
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
