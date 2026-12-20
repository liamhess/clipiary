// marked 4.3 (the release notes) ships no types: the one function used here.
declare module "marked" {
  export const marked: {
    lexer(src: string, options?: { gfm?: boolean }): unknown[];
  };
}
