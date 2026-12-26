package proposalpdf

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	pageW   = 595.28
	pageH   = 841.89
	margin  = 40.0
	usableW = pageW - 2*margin
)

type rgb struct{ r, g, b float64 }

func hex(v uint32) rgb {
	return rgb{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}
}

func parseHexColor(s string) (rgb, bool) {
	if len(s) != 7 || s[0] != '#' {
		return rgb{}, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return rgb{}, false
	}
	return hex(uint32(v)), true
}

func (c rgb) mix(o rgb, t float64) rgb {
	return rgb{c.r + (o.r-c.r)*t, c.g + (o.g-c.g)*t, c.b + (o.b-c.b)*t}
}

func (c rgb) ops() string { return fnum(c.r) + " " + fnum(c.g) + " " + fnum(c.b) }

// Brand tokens (docs/BRAND.md).
var (
	colorInk     = hex(0x0B1533)
	colorMuted   = hex(0x5A6684)
	colorSurface = hex(0xF4F7FF)
	colorMint    = hex(0x8DF5B5)
	colorSaving  = hex(0x0B7A43)
	colorDanger  = hex(0xB42318)
	colorBrand   = hex(0x0A4DFF)
	colorWhite   = hex(0xffffff)
	colorLine    = colorMuted.mix(colorWhite, 0.72)
	colorSubtle  = colorMuted.mix(colorWhite, 0.30)
)

type style struct {
	font  *font
	size  float64
	color rgb
	track float64
}

func (st style) width(s string) float64 { return st.font.width(s, st.size, st.track) }

func (st style) with(c rgb) style { st.color = c; return st }

// fit truncates s with an ellipsis until it fits maxW.
func (st style) fit(s string, maxW float64) string {
	if st.width(s) <= maxW {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 && st.width(string(runes)+"…") > maxW {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimSpace(string(runes)) + "…"
}

// wrap breaks s into lines that fit maxW, splitting words that are
// longer than a line (links, long names without spaces).
func (st style) wrap(s string, maxW float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		current := ""
		flush := func() {
			if current != "" {
				lines = append(lines, current)
				current = ""
			}
		}
		for _, word := range strings.Fields(para) {
			for st.width(word) > maxW {
				runes := []rune(word)
				n := len(runes)
				for n > 1 && st.width(string(runes[:n])) > maxW {
					n--
				}
				head := string(runes[:n])
				if current != "" {
					if st.width(current+" "+head) <= maxW {
						current += " " + head
					} else {
						flush()
						current = head
					}
				} else {
					current = head
				}
				flush()
				word = string(runes[n:])
				if word == "" {
					break
				}
			}
			if word == "" {
				continue
			}
			next := word
			if current != "" {
				next = current + " " + word
			}
			if current != "" && st.width(next) > maxW {
				flush()
				next = word
			}
			current = next
		}
		flush()
	}
	return lines
}

// wrapCap wraps and keeps at most maxLines, ellipsizing the last one.
func (st style) wrapCap(s string, maxW float64, maxLines int) []string {
	lines := st.wrap(s, maxW)
	if len(lines) <= maxLines {
		return lines
	}
	if maxLines < 1 {
		return nil
	}
	out := lines[:maxLines]
	last := out[maxLines-1]
	if st.width(last+"…") <= maxW {
		out[maxLines-1] = last + "…"
	} else {
		out[maxLines-1] = st.fit(last, maxW)
	}
	return out
}

func (st style) baseline(top, h float64) float64 {
	return top + h/2 + float64(st.font.capHeight)*st.size/1000/2
}

type shading struct {
	x, y0, y1 float64
	c0, c1    rgb
}

// builder draws the single page. Nothing paginates: callers size the
// layout to fit before drawing.
type builder struct {
	content  strings.Builder
	shadings []shading
}

func (b *builder) ops(format string, args ...any) {
	fmt.Fprintf(&b.content, format, args...)
}

func fnum(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func pdfY(y float64) float64 { return pageH - y }

func textOps(x, y float64, st style, s string) string {
	return fmt.Sprintf("BT /%s %s Tf %s rg %s Tc 1 0 0 1 %s %s Tm (%s) Tj ET\n",
		st.font.resource, fnum(st.size), st.color.ops(), fnum(st.track*st.size), fnum(x), fnum(pdfY(y)), escapePDF(s))
}

func (b *builder) text(x, y float64, st style, s string) { b.ops("%s", textOps(x, y, st, s)) }

func (b *builder) textRight(xRight, y float64, st style, s string) {
	b.text(xRight-st.width(s), y, st, s)
}

func splitCents(s string) (whole, cents string) {
	if i := strings.LastIndex(s, ","); i >= 0 && len(s)-i == 3 {
		return s[:i], s[i:]
	}
	return s, ""
}

func moneyWidth(st style, s string) float64 {
	_, cents := splitCents(s)
	if cents == "" {
		return st.width(s)
	}
	return st.width(s) + st.track*st.size
}

// money draws an amount, dimming the cents when there are any. The
// ActualText span keeps extraction whole.
func (b *builder) money(x, y float64, st style, dim rgb, s string, right bool) {
	if right {
		x -= moneyWidth(st, s)
	}
	whole, cents := splitCents(s)
	if cents == "" {
		b.text(x, y, st, s)
		return
	}
	b.ops("/Span << /ActualText (%s) >> BDC\n", escapePDF(s))
	b.text(x, y, st, whole)
	b.text(x+st.width(whole)+st.track*st.size, y, st.with(dim), cents)
	b.ops("EMC\n")
}

func roundPath(x, y, w, h, r float64) string {
	k := 0.5523 * r
	l, rt, t, bt := x, x+w, pdfY(y), pdfY(y+h)
	p := func(v ...float64) string {
		parts := make([]string, len(v))
		for i, n := range v {
			parts[i] = fnum(n)
		}
		return strings.Join(parts, " ")
	}
	return p(l+r, t) + " m " +
		p(rt-r, t) + " l " + p(rt-r+k, t, rt, t-r+k, rt, t-r) + " c " +
		p(rt, bt+r) + " l " + p(rt, bt+r-k, rt-r+k, bt, rt-r, bt) + " c " +
		p(l+r, bt) + " l " + p(l+r-k, bt, l, bt+r-k, l, bt+r) + " c " +
		p(l, t-r) + " l " + p(l, t-r+k, l+r-k, t, l+r, t) + " c h"
}

func (b *builder) fillRound(x, y, w, h, r float64, c rgb) {
	b.ops("%s rg %s f\n", c.ops(), roundPath(x, y, w, h, r))
}

func (b *builder) strokeRound(x, y, w, h, r float64, c rgb, lw float64) {
	b.ops("%s RG %s w %s S\n", c.ops(), fnum(lw), roundPath(x, y, w, h, r))
}

func (b *builder) fillRect(x, y, w, h float64, c rgb) {
	b.ops("%s rg %s %s %s %s re f\n", c.ops(), fnum(x), fnum(pdfY(y+h)), fnum(w), fnum(h))
}

func (b *builder) line(x1, y1, x2, y2 float64, c rgb, lw float64) {
	b.ops("%s RG %s w %s %s m %s %s l S\n", c.ops(), fnum(lw), fnum(x1), fnum(pdfY(y1)), fnum(x2), fnum(pdfY(y2)))
}

func (b *builder) image(name string, x, y, w, h float64) {
	b.ops("q %s 0 0 %s %s %s cm /%s Do Q\n", fnum(w), fnum(h), fnum(x), fnum(pdfY(y+h)), name)
}

func escapePDF(s string) string {
	var out strings.Builder
	for _, c := range encode(s) {
		switch {
		case c == '(' || c == ')' || c == '\\':
			out.WriteByte('\\')
			out.WriteByte(c)
		case c >= 32 && c < 127:
			out.WriteByte(c)
		default:
			fmt.Fprintf(&out, `\%03o`, c)
		}
	}
	return out.String()
}
