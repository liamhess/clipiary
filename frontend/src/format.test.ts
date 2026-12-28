import { describe, expect, it } from "vitest";
import { compact, count, highlight, lineChars, terms, when } from "./format";

const de = { id: "en-DE", grouping: ".", decimal: ",", hour24: true };

describe("numbers", () => {
  it("group as the region does", () => {
    expect(count(2500, de)).toBe("2.500");
    expect(count(999, de)).toBe("999");
    expect(count(1234567)).toBe("1,234,567");
  });
  it("compact like v1", () => {
    expect(compact(999)).toBe("999");
    expect(compact(1000)).toBe("1k");
    expect(compact(1250)).toBe("1.2k");
    expect(compact(1250, de)).toBe("1,2k");
    expect(compact(12_345)).toBe("12k");
  });
});

describe("when", () => {
  it("says Today, else the date", () => {
    const now = new Date(2026, 11, 20, 15, 0);
    expect(when(new Date(2026, 11, 20, 13, 5).toISOString(), de, now)).toBe("Today, 13:05");
    expect(when(new Date(2026, 10, 14, 23, 13).toISOString(), de, now)).toMatch(/^14 Nov 2026, 23:13$/);
  });
});

describe("highlight", () => {
  const hits = (s: string, q: string) => highlight(s, terms(q)).filter((x) => x.hit).map((x) => x.text);
  it("marks every term, case-insensitive", () => {
    expect(hits("kubectl Annotate seed", "ann K")).toEqual(["k", "Ann"]);
    expect(highlight("abc", [])).toEqual([{ text: "abc" }]);
  });
  it("caps one-character terms at 3 and all at 10", () => {
    expect(hits("a a a a a", "a")).toHaveLength(3);
    expect(hits("ab ".repeat(20), "ab")).toHaveLength(10);
  });
  it("keeps the text whole", () => {
    expect(highlight("Hello World", ["o w"]).map((s) => s.text).join("")).toBe("Hello World");
    expect(highlight("Hello World", ["lo"]).map((s) => s.text)).toEqual(["Hel", "lo", " World"]);
  });
});

describe("lineChars", () => {
  it("grows with the panel, shrinks with the font, and never gets useless", () => {
    expect(lineChars(376, 13)).toBe(23);
    expect(lineChars(800, 13)).toBeGreaterThan(70);
    expect(lineChars(376, 16)).toBeLessThan(23);
    expect(lineChars(200, 13)).toBe(12);
    expect(lineChars(376, NaN)).toBe(23);
  });
});
