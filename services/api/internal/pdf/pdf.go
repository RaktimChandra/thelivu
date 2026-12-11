// Package pdf writes simple one-font documents (invoices, reports) with no
// dependencies: text in Helvetica and Helvetica-Bold, lines and filled boxes, A4
// pages, measured in points from the top-left corner.
//
// Text is encoded in WinAnsi (Windows-1252), which covers English and most
// European names. Characters outside it (Tamil, Devanagari, the rupee sign) are
// written as "?" except ₹, which becomes "Rs."; the web pages and emails are
// unaffected. Kept deliberately small: no images, no compression, no fonts to
// embed, so the output is easy to check and nothing can go wrong in a library.
package pdf

import (
	"bytes"
	"fmt"
	"strings"
)

const (
	A4W = 595.28
	A4H = 841.89
)

type Doc struct {
	pages []*bytes.Buffer
	cur   *bytes.Buffer
	Title string
}

func New(title string) *Doc {
	d := &Doc{Title: title}
	d.AddPage()
	return d
}

func (d *Doc) AddPage() {
	d.cur = &bytes.Buffer{}
	d.pages = append(d.pages, d.cur)
}

// Color is r, g, b from 0 to 1.
type Color [3]float64

var Black = Color{0, 0, 0}

func hex(h string) Color {
	var r, g, b int
	fmt.Sscanf(strings.TrimPrefix(h, "#"), "%02x%02x%02x", &r, &g, &b)
	return Color{float64(r) / 255, float64(g) / 255, float64(b) / 255}
}

// Hex makes a Color from "#rrggbb".
func Hex(h string) Color { return hex(h) }

// Text writes s with its baseline at (x, y) from the top-left.
func (d *Doc) Text(x, y, size float64, bold bool, c Color, s string) {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(d.cur, "BT /%s %.2f Tf %.3f %.3f %.3f rg %.2f %.2f Td (%s) Tj ET\n",
		font, size, c[0], c[1], c[2], x, A4H-y, escape(Encode(s)))
}

// TextRight writes s ending at x.
func (d *Doc) TextRight(x, y, size float64, bold bool, c Color, s string) {
	d.Text(x-Width(s, size, bold), y, size, bold, c, s)
}

// Wrap writes s within width w from (x, y), moving down by lead per line; returns
// the y of the next free line.
func (d *Doc) Wrap(x, y, w, size, lead float64, bold bool, c Color, s string) float64 {
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			try := strings.TrimSpace(line + " " + word)
			if line != "" && Width(try, size, bold) > w {
				d.Text(x, y, size, bold, c, line)
				y += lead
				line = word
			} else {
				line = try
			}
		}
		d.Text(x, y, size, bold, c, line)
		y += lead
	}
	return y
}

func (d *Doc) Line(x1, y1, x2, y2, width float64, c Color) {
	fmt.Fprintf(d.cur, "%.3f %.3f %.3f RG %.2f w %.2f %.2f m %.2f %.2f l S\n", c[0], c[1], c[2], width, x1, A4H-y1, x2, A4H-y2)
}

func (d *Doc) Box(x, y, w, h float64, c Color) {
	fmt.Fprintf(d.cur, "%.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f\n", c[0], c[1], c[2], x, A4H-y-h, w, h)
}

// Bytes is the finished PDF.
func (d *Doc) Bytes() []byte {
	var b bytes.Buffer
	var offs []int
	obj := func(body string) {
		offs = append(offs, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offs), body)
	}
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	n := len(d.pages)
	// 1 catalog, 2 pages, 3-4 fonts, 5 info, then a page and its content per page.
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, n)
	for i := range d.pages {
		kids[i] = fmt.Sprintf("%d 0 R", 6+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	obj(fmt.Sprintf("<< /Title (%s) /Producer (Thelivu) >>", escape(Encode(d.Title))))
	for i, p := range d.pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", A4W, A4H, 7+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", p.Len()+1, p.String()))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info 5 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes()
}

// Encode turns s into WinAnsi bytes: ₹ as "Rs.", other characters outside the
// encoding as "?".
func Encode(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '₹':
			b.WriteString("Rs.")
		case r == '\t':
			b.WriteByte(' ')
		case r >= 32 && r <= 126, r >= 0xA0 && r <= 0xFF:
			b.WriteByte(byte(r))
		default:
			if c, ok := cp1252[r]; ok {
				b.WriteByte(c)
			} else if r >= 32 {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}

var cp1252 = map[rune]byte{'€': 0x80, '‚': 0x82, '„': 0x84, '…': 0x85, '‘': 0x91, '’': 0x92, '“': 0x93, '”': 0x94, '•': 0x95, '–': 0x96, '—': 0x97, '™': 0x99}

func escape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`, "\r", "", "\n", " ").Replace(s)
}

// Width of s in points at size.
func Width(s string, size float64, bold bool) float64 {
	t := helv
	if bold {
		t = helvBold
	}
	w := 0
	for _, c := range []byte(Encode(s)) {
		if c >= 32 && c <= 126 {
			w += t[c-32]
		} else {
			w += 556
		}
	}
	return float64(w) * size / 1000
}

// Helvetica and Helvetica-Bold widths for characters 32-126 (Adobe AFM).
var helv = [95]int{278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015,
	667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611,
	278, 278, 278, 469, 556, 333,
	556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500,
	334, 260, 334, 584}

var helvBold = [95]int{278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611, 975,
	722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611,
	333, 278, 333, 584, 556, 333,
	556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611, 611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500,
	389, 280, 389, 584}
