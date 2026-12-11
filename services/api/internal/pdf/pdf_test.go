package pdf

import (
	"bytes"
	"regexp"
	"strconv"
	"testing"
)

func TestDocumentIsWellFormed(t *testing.T) {
	d := New("Invoice TLV/2026-27/0001")
	d.Text(40, 60, 18, true, Black, "Tax invoice (paid)")
	d.TextRight(555, 60, 10, false, Hex("#4f625d"), "₹ 17,700.00")
	d.Line(40, 70, 555, 70, 0.5, Black)
	d.Box(40, 80, 100, 20, Hex("#e8f0ee"))
	d.AddPage()
	d.Wrap(40, 60, 200, 10, 13, false, Black, "A long note that will need to wrap over several lines to fit the box width given.")
	b := d.Bytes()
	if !bytes.HasPrefix(b, []byte("%PDF-1.4")) || !bytes.HasSuffix(b, []byte("%%EOF\n")) {
		t.Fatal("header or trailer missing")
	}
	// Every xref offset points at the start of its object.
	m := regexp.MustCompile(`startxref\n(\d+)`).FindSubmatch(b)
	start, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(b[start:], []byte("xref\n0 10\n")) {
		t.Fatalf("startxref wrong: %q", b[start:start+12])
	}
	offs := regexp.MustCompile(`(\d{10}) 00000 n`).FindAllSubmatch(b[start:], -1)
	for i, o := range offs {
		at, _ := strconv.Atoi(string(o[1]))
		if want := strconv.Itoa(i+1) + " 0 obj"; !bytes.HasPrefix(b[at:], []byte(want)) {
			t.Fatalf("object %d not at its offset", i+1)
		}
	}
	if !bytes.Contains(b, []byte("(Rs. 17,700.00) Tj")) || !bytes.Contains(b, []byte("/Count 2")) {
		t.Fatal("content")
	}
}

func TestEncodeAndEscape(t *testing.T) {
	if got := Encode("Café – ₹5 தமிழ்"); got != "Caf\xe9 \x96 Rs.5 ?????" {
		t.Fatalf("%q", got)
	}
	if got := escape(`a(b)c\`); got != `a\(b\)c\\` {
		t.Fatal(got)
	}
	if w := Width("Hello", 10, false); w < 22 || w > 24 {
		t.Fatal("Helvetica width of Hello at 10 pt is about 22.8", w)
	}
}
