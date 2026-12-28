package history

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Excerpt is the matching part of the text for a row that hides it: the line
// with most of the hidden terms, or two pieces when one doesn't have them all.
// It's nil when the row's lines (each width characters, a cautious guess)
// already show every term that's in the text. at is where Find found the
// terms: the text isn't searched again, whatever its length.
//
// The row shows it as its last line, or as a second one if it has only one:
// what that line showed before counts as hidden too.
func (it *Item) Excerpt(terms [][]byte, at []int, width, lines int) []string {
	if width <= 0 || lines <= 0 || len(terms) == 0 {
		return nil
	}
	end := len(it.corpus) - len(strings.ToLower(it.corpusTail()))
	hidden := func(lines int) (out []int) {
		shown := strings.ToLower(squeeze(it.display, width*lines))
		for i, t := range terms {
			if at[i] < end && !strings.Contains(shown, string(t)) {
				out = append(out, i)
			}
		}
		return out
	}
	if len(hidden(lines)) == 0 {
		return nil
	}
	need := hidden(max(1, lines-1))
	missing := func(w window) (n, first int) {
		first = -1
		for _, i := range need {
			if !bytes.Contains(it.corpus[w.from:w.to], terms[i]) {
				if n++; first < 0 {
					first = i
				}
			}
		}
		return n, first
	}
	best, least := need[0], len(terms)+1
	for _, i := range need {
		if n, _ := missing(it.around(at[i], len(terms[i]), end, width, width)); n < least {
			best, least = i, n
		}
	}
	if least == 0 {
		return []string{it.cut(it.around(at[best], len(terms[best]), end, width, 2*width))}
	}
	half := max(width/2, 1)
	other := best
	if _, i := missing(it.around(at[best], len(terms[best]), end, half, half)); i >= 0 {
		other = i
	}
	a, b := best, other
	if at[b] < at[a] {
		a, b = b, a
	}
	return []string{
		it.cut(it.around(at[a], len(terms[a]), end, half, half)),
		it.cut(it.around(at[b], len(terms[b]), end, half, 2*width)),
	}
}

// window is a part of the corpus, within one line.
type window struct {
	from, to int
	// before, after: the line has more there
	before, after bool
}

// scanCap is how far around a match its line is looked at, in bytes.
const scanCap = 2000

// around returns the line of the match at p (n bytes long): from its start if
// the match is in the first width characters, else from a third of them before
// it; length characters at most.
func (it *Item) around(p, n, end, width, length int) window {
	c := it.corpus[:end]
	// back to the line's start, or as far as fits before the match
	back := func(limit int) (from int, start bool) {
		from = p
		space := false
		for k := 0; ; {
			if from == 0 || c[from-1] == '\n' {
				return from, true
			}
			if k >= limit || p-from >= scanCap {
				return from, false
			}
			r, size := utf8.DecodeLastRune(c[:from])
			from -= size
			// the row shows a run of spaces as one
			if s := unicode.IsSpace(r); !s || !space {
				k++
				space = s
			}
		}
	}
	w := window{}
	from, start := back(max(0, width-utf8.RuneCount(c[p:p+n])))
	if !start {
		from, _ = back(width / 3)
		w.before = true
		// from a word's start, if there's one
		if i := bytes.IndexAny(c[from:p], " \t"); i >= 0 {
			from += i
		}
	}
	for from < p {
		r, size := utf8.DecodeRune(c[from:])
		if !unicode.IsSpace(r) {
			break
		}
		from += size
	}
	w.from, w.to = from, from
	for k := 0; w.to < end && c[w.to] != '\n'; k++ {
		if k >= length && w.to >= p+n {
			w.after = true
			break
		}
		_, size := utf8.DecodeRune(c[w.to:])
		w.to += size
	}
	return w
}

// cut is w as the text has it. Lowercasing a few letters (İ, K) changes their
// length and so the positions after them: there it stays lowercase.
func (it *Item) cut(w window) string {
	s := string(it.corpus[w.from:w.to])
	if w.to <= len(it.Text) {
		if t := it.Text[w.from:w.to]; strings.ToLower(t) == s {
			s = t
		}
	}
	s = strings.TrimSpace(s)
	if w.before {
		s = "…" + s
	}
	if w.after {
		s += "…"
	}
	return s
}

// squeeze returns the first n characters of s, a run of spaces counting (and written) as one.
func squeeze(s string, n int) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		sp := unicode.IsSpace(r)
		if sp && space {
			continue
		}
		if n == 0 {
			break
		}
		n--
		space = sp
		b.WriteRune(r)
	}
	return b.String()
}
