/**
 * The few SF Symbols v1 used, as small inline SVGs (currentColor, 1em by default).
 */
import type { SVGProps } from "react";

type P = SVGProps<SVGSVGElement> & { size?: number };

function Svg({ size, children, ...p }: P & { children: React.ReactNode }) {
  const s = size ?? 12;
  return (
    <svg width={s} height={s} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth={1.5} strokeLinecap="round" strokeLinejoin="round" aria-hidden {...p}>
      {children}
    </svg>
  );
}

export const Magnifier = (p: P) => (
  <Svg {...p}>
    <circle cx="7" cy="7" r="4.5" />
    <path d="M10.5 10.5 14 14" />
  </Svg>
);
export const Gear = (p: P) => (
  <Svg {...p} strokeWidth={1.6}>
    <circle cx="8" cy="8" r="4.3" />
    <circle cx="8" cy="8" r="1.6" />
    {[0, 45, 90, 135, 180, 225, 270, 315].map((a) => (
      <rect key={a} x="6.7" y="0.9" width="2.6" height="2.8" rx="0.6" fill="currentColor" stroke="none" transform={`rotate(${a} 8 8)`} />
    ))}
  </Svg>
);
export const Question = (p: P) => (
  <Svg {...p}>
    <circle cx="8" cy="8" r="6.3" />
    <path d="M6.2 6.2a1.9 1.9 0 1 1 2.6 1.75c-.5.2-.8.6-.8 1.1v.4" />
    <circle cx="8" cy="11.6" r=".4" fill="currentColor" />
  </Svg>
);
export const Trash = (p: P) => (
  <Svg {...p}>
    <path d="M2.5 4h11M6 4V2.5h4V4M4 4l.7 9.5h6.6L12 4" />
  </Svg>
);
export const XCircle = (p: P) => (
  <Svg {...p}>
    <circle cx="8" cy="8" r="6.3" />
    <path d="m5.8 5.8 4.4 4.4M10.2 5.8l-4.4 4.4" />
  </Svg>
);
export const XCircleFill = (p: P) => (
  <Svg {...p} stroke="none">
    <circle cx="8" cy="8" r="6.5" fill="currentColor" />
    <path d="m5.8 5.8 4.4 4.4M10.2 5.8l-4.4 4.4" stroke="black" strokeOpacity=".75" strokeWidth={1.5} strokeLinecap="round" />
  </Svg>
);
export const ArrowDownCircle = (p: P) => (
  <Svg {...p}>
    <circle cx="8" cy="8" r="6.3" />
    <path d="M8 4.8v6.2M5.4 8.6 8 11.2l2.6-2.6" />
  </Svg>
);
export const Star = ({ filled, ...p }: P & { filled?: boolean }) => (
  <Svg {...p} strokeWidth={1.3}>
    <path d="m8 1.6 1.95 4.1 4.45.55-3.27 3.08.84 4.42L8 11.55l-3.97 2.2.84-4.42L1.6 6.25l4.45-.55Z" fill={filled ? "currentColor" : "none"} />
  </Svg>
);
export const XMark = (p: P) => (
  <Svg {...p}>
    <path d="m4 4 8 8M12 4l-8 8" />
  </Svg>
);
export const Docs = (p: P) => (
  <Svg {...p} strokeWidth={1.3}>
    <rect x="5" y="4.5" width="8" height="10" rx="1.5" />
    <path d="M3 11.5V3a1.5 1.5 0 0 1 1.5-1.5H10" />
  </Svg>
);
export const CursorRays = (p: P) => (
  <Svg {...p} strokeWidth={1.3}>
    <path d="m7 7 7 2.6-3 1.1L9.8 14Z" fill="currentColor" />
    <path d="M5 1.5v2M1.5 5h2M2.5 2.5 3.9 3.9M7.6 2.5 6.4 3.7M2.5 7.6l1.2-1.2" />
  </Svg>
);
export const Photo = (p: P) => (
  <Svg {...p} strokeWidth={1.3}>
    <rect x="1.5" y="3" width="13" height="10" rx="1.5" />
    <circle cx="5.5" cy="6.5" r="1.2" />
    <path d="m1.8 12 4-3.8 3 2.6 2-1.8 3.4 3" />
  </Svg>
);
export const Link = (p: P) => (
  <Svg {...p} strokeWidth={1.4}>
    <path d="M6.8 9.2a2.8 2.8 0 0 0 4 0l2-2a2.8 2.8 0 0 0-4-4l-.7.7M9.2 6.8a2.8 2.8 0 0 0-4 0l-2 2a2.8 2.8 0 0 0 4 4l.7-.7" />
  </Svg>
);
