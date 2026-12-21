import { useEffect, useRef, useState } from "react";
import { api } from "../api";
import { setOverlay, useApp } from "../store/store";
import { Markdown } from "./Markdown";
import { announcement, hint, megabytes, resolveLink, summary } from "./update";

const openLink = (url: string) => void api.openURL(url).catch(() => {});

/**
 * Opens the overlay by itself once per new version, as soon as a check found
 * it while the panel is open (Go answers true only once).
 */
export function useAnnounce() {
  const version = useApp((s) => announcement(s.update, { open: s.panel.open, overlay: s.overlay }));
  useEffect(() => {
    if (!version) return;
    void api.announceUpdate(version).then((mine) => {
      if (mine && !useApp.getState().overlay) setOverlay({ kind: "update" });
    }, () => {});
  }, [version]);
}

/**
 * v1's in-panel update overlay, above the footer: checking, up to date, the
 * release notes of every version in between with Install / Skip / Later, the
 * download's progress, errors. The panel stays open while it shows.
 */
export function UpdateOverlay() {
  const st = useApp((s) => s.update);
  const [busy, setBusy] = useState(false);
  const primary = useRef<HTMLButtonElement>(null);
  const offer = st?.offer;
  const installing = !!st?.installing;
  useEffect(() => {
    primary.current?.focus();
  }, [!!offer]);
  const close = () => {
    if (!installing) setOverlay(undefined);
  };
  const install = () => {
    if (!offer) return;
    if (st.cannotInstall) return openLink(offer.url);
    setBusy(true);
    // the app quits once it's installed; a failure comes back as the status' error
    void api
      .installUpdate()
      .catch(() => {})
      .finally(() => setBusy(false));
  };
  const line = summary(st);
  const title = installing ? "Updating Clipiary" : offer ? (hint(st) ? "Update Available" : "Skipped Update") : st?.error ? "Update Failed" : "Check for Updates";
  return (
    <div
      role="dialog"
      aria-label="Updates"
      className="cl-card cl-sheet relative flex max-h-[60%] min-h-0 flex-col gap-2 bg-sheet! p-3 shadow-[0_4px_18px_rgb(0_0_0/0.5)]"
      onKeyDown={(e) => {
        if (e.key === "Escape") {
          e.stopPropagation();
          close();
        }
      }}
    >
      <div className="text-[13px] font-semibold">{title}</div>
      {line ? (
        <div aria-live="polite" className="text-[12px] text-fg">
          {line}
          {st?.installing === "download" ? (
            <div role="progressbar" aria-label="Download" aria-valuenow={Math.floor((st.progress ?? 0) * 100)} className="mt-1.5 h-1 w-full overflow-hidden rounded bg-ink/15">
              <div className="h-full bg-accent" style={{ width: `${Math.floor((st.progress ?? 0) * 100)}%` }} />
            </div>
          ) : null}
        </div>
      ) : null}
      {st?.error ? (
        <div role="alert" aria-label="Update error" className="text-[12px] break-words text-danger select-text">
          {st.error}
        </div>
      ) : null}
      {offer ? (
        <div aria-label="Release notes" className="cl-scroll min-h-0 flex-1 rounded-md bg-well px-2.5 py-1.5 text-[12px] text-fg-muted select-text">
          {offer.notes.map((n) => (
            <section key={n.version} aria-label={`Clipiary ${n.version}`} className="mb-2">
              <h3 className="border-b border-ink/15 pb-0.5 text-fg">
                <span className="font-semibold">{n.version}</span>
                {n.prerelease ? <span className="ml-2 text-warning">release candidate</span> : null}
                {n.date ? <span className="ml-2 text-fg-muted">{n.date}</span> : null}
              </h3>
              {n.body ? <Markdown text={n.body} onLink={openLink} resolve={(h) => resolveLink(h, n.version)} /> : <p className="my-1 italic">No notes.</p>}
            </section>
          ))}
        </div>
      ) : null}
      <div className="flex items-center justify-end gap-2 text-[12px]">
        {offer ? (
          <>
            {!installing && offer.version !== st.skipped ? (
              <Button onClick={() => void api.skipUpdate(offer.version).then(() => setOverlay(undefined), () => {})}>Skip This Version</Button>
            ) : null}
            <span className="flex-1" />
            {!installing ? <Button onClick={close}>Later</Button> : null}
            <Button
              ref={primary}
              primary
              disabled={installing || busy}
              title={st.cannotInstall ? `${st.cannotInstall}: opens the release page` : undefined}
              onClick={install}
            >
              {st.cannotInstall ? "Visit Website" : `Install${offer.size ? ` (${megabytes(offer.size)})` : ""}`}
            </Button>
          </>
        ) : (
          <>
            {!st?.checking ? (
              <Button onClick={() => void api.checkUpdate().catch(() => {})}>Check Again</Button>
            ) : null}
            <Button ref={primary} primary onClick={close}>
              {st?.checking ? "Cancel" : "OK"}
            </Button>
          </>
        )}
      </div>
    </div>
  );
}

function Button({ primary, ...p }: React.ButtonHTMLAttributes<HTMLButtonElement> & { primary?: boolean; ref?: React.Ref<HTMLButtonElement> }) {
  return (
    <button
      type="button"
      {...p}
      className={`rounded-md px-3 py-1 font-medium disabled:opacity-50 ${primary ? "bg-accent text-on-accent" : "bg-ink/12 text-fg hover:bg-ink/18"}`}
    />
  );
}
