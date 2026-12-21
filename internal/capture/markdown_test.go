package capture

import "testing"

func TestMarkdownFromHTML(t *testing.T) {
	cases := map[string]string{
		`<h1>Title</h1><p>Some <b>bold</b> and <em>italic</em> and <s>gone</s>.</p>`: "# Title\n\nSome **bold** and *italic* and ~~gone~~.",
		`<h3>Three</h3>`:            "### Three",
		`<p>a<br>b</p><hr><p>c</p>`: "a\nb\n\n---\n\nc",
		`<pre>  code
  here</pre>`: "```\n  code\n  here\n```",
		`<p>Use <code>ls -la</code> now</p>`:                                            "Use `ls -la` now",
		`<a href="https://x.dev/a">x</a> <a href='y'>y</a> <a href=z>z</a> <a>none</a>`: "[x](https://x.dev/a) [y](y) [z](z) [none]",
		`<ul><li>one</li><li>two<ul><li>nested</li></ul></li></ul>`:                     "- one\n- two\n\n  - nested", // v1's output: <ul> and <li> each start a line
		`<ol><li><p>first</p></li><li>second</li></ol>`:                                 "1. first\n\n2. second",
		`<blockquote>quoted</blockquote>`:                                               "> quoted",
		`<table><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table>`:     "| A | B |\n| --- | --- |\n| 1 | 2 |",
		`<html><head><title>t</title><style>p{}</style></head><body><!-- c --><p>x &amp; y &lt;z&gt; &quot;q&quot; &#39;s&#39;&nbsp;!</p><script>alert(1)</script></body></html>`: `x & y <z> "q" 's' !`,
		"<p>lots   of\n\n  space</p>":              "lots of space",
		`<div><span>a</span> <span>b</span></div>`: "a b",
		`<img src="x.png"/>text`:                   "text",
		`<P>Upper</P>`:                             "Upper",
	}
	for in, want := range cases {
		if got := MarkdownFromHTML(in); got != want {
			t.Errorf("%s\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestMarkdownFromRTF(t *testing.T) {
	runs := []Run{
		{Text: "Heading\n", Size: 24, Bold: true},
		{Text: "Body with ", Size: 12},
		{Text: "bold", Size: 12, Bold: true},
		{Text: ", ", Size: 12},
		{Text: "both", Size: 12, Bold: true, Italic: true},
		{Text: ", ", Size: 12},
		{Text: "code", Size: 12, Mono: true},
		{Text: " and a ", Size: 12},
		{Text: "link", Size: 12, Link: "https://x.dev"},
		{Text: ".\n\n  \nLast￼ line", Size: 12, Italic: true},
	}
	want := "## **Heading**\n\nBody with **bold**, ***both***, `code` and a [link](https://x.dev)*.*\n\n*Last line*"
	if got := MarkdownFromRTF(runs); got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
	for pt, want := range map[float64]string{30: "# ", 26: "## ", 21: "### ", 18: "#### ", 15: "##### ", 13: ""} {
		if got := headingPrefix(pt); got != want {
			t.Errorf("%v: %q", pt, got)
		}
	}
}
