package capture

import (
	"regexp"
	"strings"

	"github.com/liamhess/clipiary/internal/history"
)

// MarkdownOf converts an item's rich text to Markdown (v1's
// MarkdownSerializer): the HTML if it has some, else the RTF, else its text.
func MarkdownOf(it *history.Item) string {
	switch {
	case it.HTMLData != "":
		return MarkdownFromHTML(it.HTMLData)
	case len(it.RTFData) > 0 && RTFRuns != nil:
		return MarkdownFromRTF(RTFRuns(it.RTFData))
	}
	return it.Text
}

// RTFRuns decodes RTF into its runs of equal formatting (package macos:
// NSAttributedString); nil: no RTF conversion (Markdown is the plain text then).
var RTFRuns func(rtf []byte) []Run

// Run is a stretch of RTF text with one formatting.
type Run struct {
	Text   string  `json:"text"`
	Bold   bool    `json:"bold,omitempty"`
	Italic bool    `json:"italic,omitempty"`
	Mono   bool    `json:"mono,omitempty"`
	Link   string  `json:"link,omitempty"`
	Size   float64 `json:"size,omitempty"`
}

var (
	hrefRe     = regexp.MustCompile(`(?i)href\s*=\s*(?:"([^"]*)"|'([^']*)'|(\S+))`)
	spaceRe    = regexp.MustCompile(`[ \t\r\n]+`)
	newlinesRe = regexp.MustCompile(`\n{3,}`)
	voidTags   = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true,
		"link": true, "meta": true, "param": true, "source": true, "track": true, "wbr": true}
	blockTags = map[string]bool{"p": true, "div": true, "section": true, "article": true, "header": true, "footer": true, "main": true, "nav": true, "aside": true}
	entities  = strings.NewReplacer("&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&#39;", "'")
)

type list struct {
	ordered bool
	counter int
}

// htmlConverter is v1's HTMLConverter: a tag scanner, no DOM.
type htmlConverter struct {
	src                []rune
	i                  int
	out                strings.Builder
	inPre              bool
	skip               int // inside script, style, head
	hrefs              []string
	lists              []list
	afterListMarker    bool // a <p> right after a list marker adds no blank line
	tableFirstRowDone  bool
	tableFirstRowCells int
}

// MarkdownFromHTML converts HTML to Markdown.
func MarkdownFromHTML(html string) string {
	c := &htmlConverter{src: []rune(html)}
	for c.i < len(c.src) {
		if c.src[c.i] == '<' {
			c.tag()
		} else {
			c.text()
		}
	}
	return strings.TrimSpace(newlinesRe.ReplaceAllString(c.out.String(), "\n\n"))
}

func (c *htmlConverter) has(prefix string) bool {
	return strings.HasPrefix(string(c.src[c.i:min(c.i+len(prefix), len(c.src))]), prefix)
}

func (c *htmlConverter) last() rune {
	s := c.out.String()
	if s == "" {
		return 0
	}
	r := []rune(s)
	return r[len(r)-1]
}

func (c *htmlConverter) tag() {
	c.i++ // '<'
	if c.has("!") {
		if c.has("!--") {
			c.i += 3
			for c.i < len(c.src) {
				if c.has("-->") {
					c.i += 3
					break
				}
				c.i++
			}
		} else {
			for c.i < len(c.src) && c.src[c.i] != '>' {
				c.i++
			}
			if c.i < len(c.src) {
				c.i++
			}
		}
		return
	}
	closing := c.i < len(c.src) && c.src[c.i] == '/'
	if closing {
		c.i++
	}
	var name strings.Builder
	for c.i < len(c.src) && !strings.ContainsRune("> \t\n\r/", c.src[c.i]) {
		name.WriteRune(c.src[c.i])
		c.i++
	}
	var attrs strings.Builder
	for c.i < len(c.src) && c.src[c.i] != '>' {
		attrs.WriteRune(c.src[c.i])
		c.i++
	}
	a := attrs.String()
	selfClose := strings.HasSuffix(a, "/")
	a = strings.TrimSuffix(a, "/")
	if c.i < len(c.src) {
		c.i++ // '>'
	}
	n := strings.ToLower(name.String())
	if closing {
		c.close(n)
		return
	}
	c.open(n, a)
	if selfClose || voidTags[n] {
		c.close(n)
	}
}

func (c *htmlConverter) text() {
	start := c.i
	for c.i < len(c.src) && c.src[c.i] != '<' {
		c.i++
	}
	if c.skip > 0 {
		return
	}
	t := string(c.src[start:c.i])
	if c.inPre {
		c.out.WriteString(t)
		return
	}
	t = spaceRe.ReplaceAllString(entities.Replace(t), " ")
	switch t {
	case "":
		return
	case " ":
		// a space between inline elements, not at a block's edge
		if l := c.last(); l != 0 && l != '\n' && l != ' ' {
			c.out.WriteString(" ")
		}
		return
	}
	c.afterListMarker = false
	c.out.WriteString(t)
}

func (c *htmlConverter) open(n, attrs string) {
	if n == "script" || n == "style" || n == "head" {
		c.skip++
		return
	}
	if c.skip > 0 {
		return
	}
	w := c.out.WriteString
	switch {
	case len(n) == 2 && n[0] == 'h' && n[1] >= '1' && n[1] <= '6':
		w("\n\n" + strings.Repeat("#", int(n[1]-'0')) + " ")
	case blockTags[n]:
		if c.afterListMarker {
			c.afterListMarker = false
		} else {
			w("\n\n")
		}
	case n == "br":
		w("\n")
	case n == "hr":
		w("\n\n---\n\n")
	case n == "pre":
		c.inPre = true
		w("\n\n```\n")
	case n == "code":
		if !c.inPre {
			w("`")
		}
	case n == "strong" || n == "b":
		w("**")
	case n == "em" || n == "i":
		w("*")
	case n == "s" || n == "del":
		w("~~")
	case n == "a":
		href := ""
		if m := hrefRe.FindStringSubmatch(attrs); m != nil {
			href = m[1] + m[2] + m[3]
		}
		c.hrefs = append(c.hrefs, href)
		w("[")
	case n == "ul" || n == "ol":
		c.lists = append(c.lists, list{ordered: n == "ol"})
		w("\n")
	case n == "li":
		indent := strings.Repeat("  ", max(0, len(c.lists)-1))
		switch {
		case len(c.lists) == 0:
			w("\n- ")
		case c.lists[len(c.lists)-1].ordered:
			l := &c.lists[len(c.lists)-1]
			l.counter++
			w("\n" + indent + itoa(l.counter) + ". ")
		default:
			w("\n" + indent + "- ")
		}
		c.afterListMarker = true
	case n == "blockquote":
		w("\n\n> ")
	case n == "table":
		w("\n\n")
		c.tableFirstRowDone, c.tableFirstRowCells = false, 0
	case n == "tr":
		w("\n")
	case n == "th" || n == "td":
		w("| ")
		if !c.tableFirstRowDone {
			c.tableFirstRowCells++
		}
	}
}

func (c *htmlConverter) close(n string) {
	if n == "script" || n == "style" || n == "head" {
		c.skip = max(0, c.skip-1)
		return
	}
	if c.skip > 0 {
		return
	}
	w := c.out.WriteString
	switch {
	case len(n) == 2 && n[0] == 'h' && n[1] >= '1' && n[1] <= '6', blockTags[n]:
		w("\n\n")
	case n == "pre":
		c.inPre = false
		w("\n```\n\n")
	case n == "code":
		if !c.inPre {
			w("`")
		}
	case n == "strong" || n == "b":
		w("**")
	case n == "em" || n == "i":
		w("*")
	case n == "s" || n == "del":
		w("~~")
	case n == "a":
		href := ""
		if len(c.hrefs) > 0 {
			href = c.hrefs[len(c.hrefs)-1]
			c.hrefs = c.hrefs[:len(c.hrefs)-1]
		}
		if href == "" {
			w("]")
		} else {
			w("](" + href + ")")
		}
	case n == "ul" || n == "ol":
		if len(c.lists) > 0 {
			c.lists = c.lists[:len(c.lists)-1]
		}
		w("\n")
	case n == "li":
		c.afterListMarker = false
	case n == "th" || n == "td":
		w(" ")
	case n == "tr":
		w("|")
		if !c.tableFirstRowDone && c.tableFirstRowCells > 0 {
			w("\n|" + strings.Repeat(" --- |", c.tableFirstRowCells-1) + " --- |")
			c.tableFirstRowDone = true
		}
	}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// MarkdownFromRTF is v1's RTFConverter: a paragraph per line, inline
// formatting per run, a heading from the paragraph's largest font size.
func MarkdownFromRTF(runs []Run) string {
	var paragraphs []string
	var cur []Run
	flush := func() {
		var b strings.Builder
		maxPt := 0.0
		for _, r := range cur {
			maxPt = max(maxPt, r.Size)
			t := strings.ReplaceAll(strings.ReplaceAll(r.Text, "\n", ""), "￼", "")
			if t == "" {
				continue
			}
			switch {
			case strings.TrimSpace(t) == "":
				// whitespace takes no markers (v1 made "*  *" of an italic blank line)
			case r.Link != "":
				t = "[" + t + "](" + r.Link + ")"
			case r.Mono:
				t = "`" + t + "`"
			case r.Bold && r.Italic:
				t = "***" + t + "***"
			case r.Bold:
				t = "**" + t + "**"
			case r.Italic:
				t = "*" + t + "*"
			}
			b.WriteString(t)
		}
		cur = nil
		if t := strings.Trim(b.String(), " \t"); t != "" {
			paragraphs = append(paragraphs, headingPrefix(maxPt)+t)
		}
	}
	for _, r := range runs {
		for {
			before, after, ok := strings.Cut(r.Text, "\n")
			if !ok {
				break
			}
			if before != "" {
				cur = append(cur, Run{Text: before, Bold: r.Bold, Italic: r.Italic, Mono: r.Mono, Link: r.Link, Size: r.Size})
			}
			flush()
			r.Text = after
		}
		if r.Text != "" {
			cur = append(cur, r)
		}
	}
	flush()
	return strings.Join(paragraphs, "\n\n")
}

// headingPrefix: v1's heuristic, as body text is 10–12pt.
func headingPrefix(pt float64) string {
	switch {
	case pt >= 28:
		return "# "
	case pt >= 24:
		return "## "
	case pt >= 20:
		return "### "
	case pt >= 17:
		return "#### "
	case pt >= 14:
		return "##### "
	}
	return ""
}
