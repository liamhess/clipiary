import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { api, Events, transport, type Locale, type Preview, type PreviewState } from "../api";
import { compact, when } from "../format";

/**
 * The preview window's page (?window=preview): v1's popover beside the
 * selected row. It shows what Go says (PreviewEvent), then reports its size,
 * which Go makes the window's and shows it.
 */
export function PreviewWindow({ locale }: { locale?: Locale }) {
  const [state, setState] = useState<PreviewState>({ id: "", seq: 0 });
  const [item, setItem] = useState<{ seq: number; p: Preview }>();
  const card = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const off = transport().on<PreviewState>(Events.preview, setState);
    void api.previewState().then(setState);
    return off;
  }, []);
  useEffect(() => {
    if (!state.id) return setItem(undefined);
    let live = true;
    void api.itemPreview(state.id).then(
      (p) => live && setItem({ seq: state.seq, p }),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [state.id, state.seq]);
  useLayoutEffect(() => {
    if (!item || !card.current) return;
    const report = () => {
      const r = card.current!.getBoundingClientRect();
      void api.previewSized(item.seq, Math.ceil(r.width), Math.ceil(r.height));
    };
    // an image's size is known once it loaded
    const img = card.current.querySelector("img[data-preview]");
    if (img && !(img as HTMLImageElement).complete) img.addEventListener("load", report, { once: true });
    else report();
  }, [item]);
  if (!item) return null;
  return <PreviewCard ref={card} p={item.p} locale={locale} />;
}

export function PreviewCard({ p, locale, ref }: { p: Preview; locale?: Locale; ref?: React.Ref<HTMLDivElement> }) {
  const format = p.image ? "Image" : p.format === "rtf" ? "RTF" : p.format === "html" ? "HTML" : "Plain text";
  return (
    <div ref={ref} role="dialog" aria-label="Preview" className="cl-sheet relative flex max-h-[600px] w-[500px] flex-col overflow-hidden rounded-[10px] bg-sheet shadow-[inset_0_0_0_0.5px_rgb(255_255_255/0.15)]">
      {p.image && p.imageFile ? (
        <div className="flex justify-center p-3">
          <img data-preview src={`/cl-image/${encodeURIComponent(p.imageFile)}`} alt={p.text} className="max-h-[580px] max-w-[476px] object-contain" />
        </div>
      ) : (
        <div className="cl-scroll min-h-0 flex-1 p-3 select-text">
          <div className="text-[13px] break-words whitespace-pre-wrap text-fg">{p.fullText}</div>
          {p.truncated ? <div className="mt-1.5 text-[11px] text-fg-muted">Preview truncated at 10k characters</div> : null}
        </div>
      )}
      {p.description ? <div className="border-t border-ink/10 px-3 py-2 text-[11px] text-fg-muted">{p.description}</div> : null}
      <div className="flex items-center gap-[5px] border-t border-ink/10 bg-black/15 px-2.5 py-1.5 text-[10px] font-medium text-fg-dim">
        {p.bundleID ? <img src={`/cl-icon/${encodeURIComponent(p.bundleID)}`} alt="" className="size-3 opacity-60" onError={(e) => (e.currentTarget.style.display = "none")} /> : null}
        <span>{p.appName}</span>
        <span className="text-ink/15">·</span>
        <span>{format}</span>
        <span className="text-ink/15">·</span>
        <span>{when(p.createdAt, locale, new Date(0))}</span>
        {!p.image ? (
          <>
            <span className="text-ink/15">·</span>
            <span>{compact(p.chars, locale)} chars</span>
          </>
        ) : null}
      </div>
    </div>
  );
}
