import { useEffect, useRef } from "react";
import { useApp } from "../store/store";
import { Magnifier, XCircleFill } from "./icons";

/**
 * The search field above the list. With "always show search" off it takes no
 * room until something is typed (it still has the focus, so typing starts a
 * search), as in v1.
 */
export function Search() {
  const query = useApp((s) => s.query);
  const always = useApp((s) => s.settings?.alwaysShowSearch ?? true);
  const focus = useApp((s) => s.focusSearch);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    input.current?.focus();
  }, [focus]);
  const shown = always || query !== "";
  return (
    <div className={`cl-search flex items-center gap-2 overflow-hidden px-2.5 ${shown ? "h-[30px]" : "h-0"}`}>
      <Magnifier size={12} className="shrink-0 text-fg-muted" />
      <input
        ref={input}
        aria-label="Search clipboard history"
        placeholder="Search clipboard history"
        className="min-w-0 flex-1 bg-transparent text-[13px] text-fg outline-none placeholder:text-fg-dim"
        value={query}
        onChange={(e) => useApp.setState({ query: e.target.value })}
      />
      {query !== "" && (
        <button
          aria-label="Clear search"
          className="text-fg-muted"
          onClick={() => {
            useApp.setState({ query: "" });
            input.current?.focus();
          }}
        >
          <XCircleFill size={13} />
        </button>
      )}
    </div>
  );
}
