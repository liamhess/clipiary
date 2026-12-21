import { describe, expect, it } from "vitest";
import type { Permissions, Settings } from "../api";
import { footerStatus } from "./Footer";

const s = (o: Partial<Settings>) => ({ clipboardMonitoringEnabled: true, copyOnSelectEnabled: false, copyOnSelectSmartPasteEnabled: false, ...o }) as Settings;
const p = (o: Partial<Permissions>) => ({ accessibility: true, inputMonitoring: true, ...o });

describe("footerStatus", () => {
  it("follows v1's order", () => {
    expect(footerStatus(s({ clipboardMonitoringEnabled: false }), p({ accessibility: false })).text).toBe("Clipboard Monitoring Disabled");
    expect(footerStatus(s({ copyOnSelectEnabled: true, copyOnSelectSmartPasteEnabled: true }), p({ inputMonitoring: false, accessibility: false })).text).toBe("Input Monitoring Required");
    expect(footerStatus(s({ copyOnSelectEnabled: true }), p({ inputMonitoring: false, accessibility: false })).tip).toContain("copy-on-select");
    expect(footerStatus(s({}), p({ accessibility: false })).tip).toBe("Accessibility permissions needed for direct paste of history elements");
    expect(footerStatus(s({ copyOnSelectEnabled: true }), p({})).text).toBe("Copy-on-select ready");
    expect(footerStatus(s({}), p({})).text).toBe("Clipboard Monitoring");
    expect(footerStatus(s({ clipboardMonitoringEnabled: false }), p({ otherInstance: true })).text).toBe("Another Clipiary Is Running");
  });
});
