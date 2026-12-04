// Command text2path converts a string of text into SVG path data using a
// TrueType font. It lets brand assets ship with outlined letters instead of
// live <text>, so the artwork no longer depends on a font being installed.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

func main() {
	fontPath := flag.String("font", "", "path to a .ttf/.otf font file")
	text := flag.String("text", "", "text to convert")
	size := flag.Int("size", 100, "font size in px (ppem)")
	tracking := flag.Float64("tracking", 0, "extra letter spacing in px")
	centerX := flag.Float64("center-x", 0, "x centre of the text block")
	baselineY := flag.Float64("baseline-y", 0, "y of the text baseline")
	out := flag.String("out", "", "write path data here (default stdout)")
	flag.Parse()

	if *fontPath == "" || *text == "" {
		fmt.Fprintln(os.Stderr, "text2path: -font and -text are required")
		os.Exit(2)
	}

	d, err := os.ReadFile(*fontPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "text2path:", err)
		os.Exit(1)
	}
	f, err := sfnt.Parse(d)
	if err != nil {
		fmt.Fprintln(os.Stderr, "text2path:", err)
		os.Exit(1)
	}

	var buf sfnt.Buffer
	runes := []rune(*text)
	ppem := fixed.I(*size)

	advances := make([]float64, len(runes))
	width := 0.0
	for i, r := range runes {
		idx, err := f.GlyphIndex(&buf, r)
		if err != nil {
			fmt.Fprintln(os.Stderr, "text2path:", err)
			os.Exit(1)
		}
		adv, err := f.GlyphAdvance(&buf, idx, ppem, font.HintingNone)
		if err != nil {
			fmt.Fprintln(os.Stderr, "text2path:", err)
			os.Exit(1)
		}
		advances[i] = float64(adv) / 64
		width += advances[i]
	}
	if len(runes) > 1 {
		width += *tracking * float64(len(runes)-1)
	}

	pen := *centerX - width/2
	var sb strings.Builder
	for i, r := range runes {
		idx, err := f.GlyphIndex(&buf, r)
		if err != nil {
			fmt.Fprintln(os.Stderr, "text2path:", err)
			os.Exit(1)
		}
		segs, err := f.LoadGlyph(&buf, idx, ppem, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "text2path:", err)
			os.Exit(1)
		}
		for _, seg := range segs {
			switch seg.Op {
			case sfnt.SegmentOpMoveTo:
				fmt.Fprintf(&sb, "M%.2f %.2f", pen+float64(seg.Args[0].X)/64, *baselineY+float64(seg.Args[0].Y)/64)
			case sfnt.SegmentOpLineTo:
				fmt.Fprintf(&sb, "L%.2f %.2f", pen+float64(seg.Args[0].X)/64, *baselineY+float64(seg.Args[0].Y)/64)
			case sfnt.SegmentOpQuadTo:
				fmt.Fprintf(&sb, "Q%.2f %.2f %.2f %.2f",
					pen+float64(seg.Args[0].X)/64, *baselineY+float64(seg.Args[0].Y)/64,
					pen+float64(seg.Args[1].X)/64, *baselineY+float64(seg.Args[1].Y)/64)
			case sfnt.SegmentOpCubeTo:
				fmt.Fprintf(&sb, "C%.2f %.2f %.2f %.2f %.2f %.2f",
					pen+float64(seg.Args[0].X)/64, *baselineY+float64(seg.Args[0].Y)/64,
					pen+float64(seg.Args[1].X)/64, *baselineY+float64(seg.Args[1].Y)/64,
					pen+float64(seg.Args[2].X)/64, *baselineY+float64(seg.Args[2].Y)/64)
			}
		}
		sb.WriteString(" ")
		pen += advances[i] + *tracking
	}

	path := strings.TrimSpace(sb.String())
	if *out == "" {
		fmt.Println(path)
		return
	}
	if err := os.WriteFile(*out, []byte(path), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "text2path:", err)
		os.Exit(1)
	}
	fmt.Printf("text2path: %d glyphs, width %.2fpx -> %s\n", len(runes), width, *out)
}
