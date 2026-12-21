package main

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"image/png"
	"os"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-term/icons"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// The demonstration's window has the project's icon at every size asked
// for, and the picture is not empty: its middle column crosses the window's
// title bar, which is cyan.
func TestTheWindowHasTheProjectIcon(t *testing.T) {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1200, Height: 800})
	if err != nil {
		t.Fatal(err)
	}
	defer screen.Stop()
	ran := screen.Do(func() {
		// The program is never started, so any name does.
		d, err := newDemo(ui, "none", []string{"-"})
		if err != nil {
			t.Error(err)
			return
		}
		var sizes []int
		for _, img := range d.win.TitleIcons() {
			pixels, err := img.ToNRGBA()
			if err != nil {
				t.Error(err)
				continue
			}
			size := pixels.Rect.Dx()
			if pixels.Rect.Dy() != size {
				t.Errorf("an icon is %d x %d, not square", size, pixels.Rect.Dy())
			}
			sizes = append(sizes, size)
			// A quarter of the way down is inside the title bar.
			if c := pixels.NRGBAAt(size/2, size/4); c.R > 0x60 || c.G < 0xc0 || c.B < 0xd0 || c.A != 0xff {
				t.Errorf("at %d pixels the title bar is %v, not cyan", size, c)
			}
		}
		if !slices.Equal(sizes, iconSizes) {
			t.Errorf("the window's icons come in sizes %v, want %v", sizes, iconSizes)
		}
	})
	if !ran {
		t.Errorf("the window was not made: %v", screen.Errors())
	}
}

// The icon Windows Explorer shows for kvit-term-demo.exe is the project's
// icon as it is now: each picture in the .ico looks like the SVG drawn at
// that size, and is in the resource file the Windows build links. When this
// fails after an edit to the SVG, run winres/make-syso.sh.
func TestTheWindowsProgramHasTheProjectIcon(t *testing.T) {
	ico, err := os.ReadFile("winres/kvit-term.ico")
	if err != nil {
		t.Fatal(err)
	}
	resources, err := os.ReadFile("rsrc_windows_amd64.syso")
	if err != nil {
		t.Fatal(err)
	}
	const header, entry = 6, 16
	var sizes []int
	for i := range int(binary.LittleEndian.Uint16(ico[4:])) {
		e := ico[header+i*entry:]
		length, offset := binary.LittleEndian.Uint32(e[8:]), binary.LittleEndian.Uint32(e[12:])
		data := ico[offset : offset+length]
		if !bytes.Contains(resources, data) {
			t.Errorf("picture %d of the .ico is not in rsrc_windows_amd64.syso", i)
		}
		got, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		size := got.Bounds().Dx()
		sizes = append(sizes, size)
		drawn, err := icons.Draw(size)
		if err != nil {
			t.Fatal(err)
		}
		want, err := drawn[0].ToNRGBA()
		if err != nil {
			t.Fatal(err)
		}
		if n := differing(got.At, want.At, size); n > 0 {
			t.Errorf("at %d pixels, %d pixels of the .ico differ from the SVG", size, n)
		}
	}
	if want := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}; !slices.Equal(sizes, want) {
		t.Errorf("the .ico has sizes %v, want %v", sizes, want)
	}
}

// differing counts the pixels of two square pictures that are further apart
// than the rounding of another processor's arithmetic.
func differing(a, b func(x, y int) color.Color, size int) int {
	const rounding = 4 << 8
	far := func(p, q uint32) bool { return max(p, q)-min(p, q) > rounding }
	n := 0
	for y := range size {
		for x := range size {
			r1, g1, b1, a1 := a(x, y).RGBA()
			r2, g2, b2, a2 := b(x, y).RGBA()
			if far(r1, r2) || far(g1, g2) || far(b1, b2) || far(a1, a2) {
				n++
			}
		}
	}
	return n
}
