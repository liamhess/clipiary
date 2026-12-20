/** The text size and paste count bars' color schemes (v1's PasteCountBarScheme, RGB 0–1 × 255). */
const c = (r: number, g: number, b: number) => `rgb(${Math.round(r * 255)} ${Math.round(g * 255)} ${Math.round(b * 255)})`;
const w = (v: number) => c(v, v, v);

export const schemes: { id: string; label: string; colors: string[] }[] = [
  { id: "none", label: "No bar", colors: [] },
  { id: "neon", label: "Neon", colors: [c(0.4, 0.4, 0.95), c(0.6, 0.3, 0.85), c(0.9, 0.2, 0.75), c(0.95, 0.35, 0.55), c(0.95, 0.6, 0.3)] },
  { id: "ocean", label: "Ocean", colors: [c(0.1, 0.5, 0.7), c(0.15, 0.6, 0.75), c(0.2, 0.72, 0.8), c(0.3, 0.82, 0.82), c(0.45, 0.92, 0.85)] },
  { id: "sunset", label: "Sunset", colors: [c(0.95, 0.85, 0.25), c(0.97, 0.65, 0.2), c(0.95, 0.45, 0.2), c(0.9, 0.25, 0.25), c(0.7, 0.15, 0.3)] },
  { id: "forest", label: "Forest", colors: [c(0.2, 0.55, 0.25), c(0.3, 0.65, 0.3), c(0.45, 0.75, 0.35), c(0.6, 0.82, 0.4), c(0.78, 0.9, 0.5)] },
  { id: "ember", label: "Ember", colors: [c(0.55, 0.1, 0.1), c(0.75, 0.18, 0.1), c(0.9, 0.35, 0.1), c(0.97, 0.55, 0.15), c(1, 0.78, 0.25)] },
  { id: "aurora", label: "Aurora", colors: [c(0.1, 0.85, 0.55), c(0.2, 0.7, 0.75), c(0.35, 0.5, 0.9), c(0.55, 0.35, 0.9), c(0.75, 0.25, 0.85)] },
  { id: "monochrome", label: "Monochrome", colors: [w(0.4), w(0.5), w(0.6), w(0.72), w(0.85)] },
  { id: "candy", label: "Candy", colors: [c(0.95, 0.4, 0.6), c(0.85, 0.35, 0.8), c(0.65, 0.4, 0.95), c(0.45, 0.55, 0.95), c(0.35, 0.8, 0.95)] },
];

/** A scheme's colors; an unknown one is Neon's (v1). */
export function barColors(id: string): string[] {
  return (schemes.find((s) => s.id === id) ?? schemes[1]!).colors;
}
