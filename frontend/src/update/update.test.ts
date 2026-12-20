import { describe, expect, it } from "vitest";
import type { UpdateStatus } from "../api";
import { announcement, hint, phaseText, resolveLink, summary } from "./update";

const base: UpdateStatus = { current: "2.0.0", released: true, checkDays: 1 };
const offer = { version: "2.1.0", notes: [], url: "https://github.com/liamhess/clipiary/releases/tag/v2.1.0", size: 0 };

describe("hint", () => {
  it("offers a new version unless skipped", () => {
    expect(hint({ ...base, offer })?.version).toBe("2.1.0");
    expect(hint({ ...base, offer, skipped: "2.1.0" })).toBeUndefined();
    expect(hint(base)).toBeUndefined();
  });
});

describe("announcement", () => {
  it("opens once per version while the panel is open and free", () => {
    expect(announcement({ ...base, offer }, { open: true })).toBe("2.1.0");
    expect(announcement({ ...base, offer, announced: "2.1.0" }, { open: true })).toBeUndefined();
    expect(announcement({ ...base, offer }, { open: false })).toBeUndefined();
    expect(announcement({ ...base, offer }, { open: true, overlay: { kind: "keyboard" } })).toBeUndefined();
    expect(announcement({ ...base, offer, installing: "download" }, { open: true })).toBeUndefined();
  });
});

describe("summary", () => {
  it("says what's going on", () => {
    expect(summary({ ...base, checking: true })).toBe("Checking for updates…");
    expect(summary({ ...base, offer })).toContain("2.1.0 is available");
    expect(summary({ ...base, lastCheck: "2026-12-20T10:00:00Z" })).toBe("Clipiary 2.0.0 is up to date.");
    expect(summary({ ...base, released: false, current: "2.0.0-3-gabc" })).toContain("development build");
    expect(phaseText("download", 0.456)).toBe("Downloading… 45%");
  });
});

describe("resolveLink", () => {
  it("keeps web links, roots relative ones, drops other schemes", () => {
    expect(resolveLink("https://example.com/x", "2.1.0")).toBe("https://example.com/x");
    expect(resolveLink("docs/v2/Spec.md", "2.1.0")).toBe("https://github.com/liamhess/clipiary/blob/v2.1.0/docs/v2/Spec.md");
    expect(resolveLink("#install", "2.1.0")).toBe("https://github.com/liamhess/clipiary/blob/v2.1.0/README.md#install");
    expect(resolveLink("javascript:alert(1)", "2.1.0")).toBeUndefined();
    expect(resolveLink("//evil.example", "2.1.0")).toBeUndefined();
  });
});
