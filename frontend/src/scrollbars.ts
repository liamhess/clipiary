/**
 * Overlay scrollbars, as v1's (macOS'): a thin thumb over a scrolling area's
 * right edge, shown while it scrolls (and while it's dragged), fading out when
 * it rests. Styled native scrollbars don't do it: WebKit doesn't redraw them
 * when their style changes, and they take room.
 */

const WIDTH = 6;
const INSET = 2;
const MIN = 24;
const REST_MS = 900;

interface Bar {
  thumb: HTMLDivElement;
  timer?: number;
  dragging?: boolean;
  /** the track's distance from the area's top and bottom */
  inset: number;
}

const bars = new WeakMap<Element, Bar>();

function bar(el: HTMLElement): Bar {
  let b = bars.get(el);
  if (b && b.thumb.isConnected) return b;
  const thumb = document.createElement("div");
  thumb.className = "cl-thumb";
  thumb.setAttribute("aria-hidden", "true");
  document.body.appendChild(thumb);
  b = { thumb, inset: INSET };
  bars.set(el, b);
  const nb = b;
  // dragging the thumb scrolls, as a scrollbar's does
  thumb.addEventListener("mousedown", (e) => {
    e.preventDefault();
    e.stopPropagation();
    const startY = e.clientY;
    const startTop = el.scrollTop;
    const track = el.clientHeight - 2 * nb.inset - thumb.offsetHeight;
    const per = track > 0 ? (el.scrollHeight - el.clientHeight) / track : 0;
    nb.dragging = true;
    const move = (m: MouseEvent) => {
      el.scrollTop = startTop + (m.clientY - startY) * per;
    };
    const up = () => {
      nb.dragging = false;
      window.removeEventListener("mousemove", move, true);
      window.removeEventListener("mouseup", up, true);
      rest(el, nb);
    };
    window.addEventListener("mousemove", move, true);
    window.addEventListener("mouseup", up, true);
  });
  return b;
}

function rest(el: HTMLElement, b: Bar) {
  clearTimeout(b.timer);
  b.timer = window.setTimeout(() => {
    if (b.dragging) return;
    b.thumb.removeAttribute("data-shown");
    el.removeAttribute("data-scrolling");
    if (!el.isConnected) b.thumb.remove();
  }, REST_MS);
}

/**
 * The rounded corner el's right edge is in (its own, or the box around it that shares that edge, as the
 * list's content pane): the thumb keeps clear of it, inside the shape.
 */
function cornerRadius(el: HTMLElement): number {
  const right = el.getBoundingClientRect().right;
  for (let e: HTMLElement | null = el; e && e !== document.body; e = e.parentElement) {
    if (Math.abs(e.getBoundingClientRect().right - right) > 1) break;
    const radius = parseFloat(getComputedStyle(e).borderTopRightRadius) || 0;
    if (radius > 0) return radius;
  }
  return 0;
}

/** Shows el's thumb where its scroll position puts it. */
function show(el: HTMLElement) {
  const range = el.scrollHeight - el.clientHeight;
  if (range <= 0) return;
  const b = bar(el);
  const r = el.getBoundingClientRect();
  const inset = Math.max(INSET, cornerRadius(el));
  b.inset = inset;
  const track = el.clientHeight - 2 * inset;
  const h = Math.max(MIN, (track * el.clientHeight) / el.scrollHeight);
  const top = r.top + el.clientTop + inset + ((track - h) * el.scrollTop) / range;
  Object.assign(b.thumb.style, { top: `${top}px`, left: `${r.right - el.clientLeft - INSET - WIDTH}px`, height: `${h}px`, width: `${WIDTH}px` });
  b.thumb.setAttribute("data-shown", "");
  el.setAttribute("data-scrolling", "");
  rest(el, b);
}

/** Puts overlay scrollbars on the page's scrolling areas (.cl-scroll). */
export function installScrollbars() {
  document.addEventListener(
    "scroll",
    (e) => {
      const el = e.target;
      if (el instanceof HTMLElement && el.classList.contains("cl-scroll")) show(el);
    },
    true,
  );
}
