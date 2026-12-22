import { beforeEach, describe, expect, it } from "vitest";
import { setTransport } from "../api";
import { hover, panelClosed, panelOpened, useApp } from "./store";

const view = { rows: [], total: 0, query: "" };

describe("the hovered row", () => {
  beforeEach(() => {
    setTransport({ call: <T>() => Promise.resolve(view as T), on: () => () => {} });
    useApp.setState({ hovered: undefined });
  });

  it("is the last one entered, also when the one before never got its leave", () => {
    hover("a", true);
    hover("b", true);
    expect(useApp.getState().hovered).toBe("b");
    hover("a", false); // late
    expect(useApp.getState().hovered).toBe("b");
    hover("b", false);
    expect(useApp.getState().hovered).toBeUndefined();
  });

  it("is none once the panel closed or opened", () => {
    hover("a", true);
    panelClosed();
    expect(useApp.getState().hovered).toBeUndefined();
    hover("a", true);
    panelOpened();
    expect(useApp.getState().hovered).toBeUndefined();
  });
});
