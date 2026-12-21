// Command appicon writes the icon of kvit-term-demo.exe,
// cmd/kvit-term-demo/winres/kvit-term.ico, drawn from icons/kvit-term.svg.
// cmd/kvit-term-demo/winres/make-syso.sh runs it, then puts the .ico into
// the resource file the Windows build links; run that script after editing
// the SVG.
//
// The drawing is done by unison's own raster canvas, so nothing has to be
// installed. The .ico holds a PNG at each size, which Windows reads since
// Vista.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kvit-s/kvit-term/icons"
)

const ico = "cmd/kvit-term-demo/winres/kvit-term.ico"

// sizes are those Windows Explorer shows a program's icon at, from a list's
// small icons to extra large ones, with the steps display scaling adds.
var sizes = []int{16, 20, 24, 32, 40, 48, 64, 128, 256}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "appicon:", err)
		os.Exit(1)
	}
}

func run() error {
	images, err := icons.Draw(sizes...)
	if err != nil {
		return err
	}
	pngs := make([][]byte, len(images))
	for i, img := range images {
		if pngs[i], err = img.ToPNG(9); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.FromSlash(ico), pack(pngs), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", ico)
	return nil
}

// pack is an .ico of the pictures, one for each of sizes: its header, a
// directory entry for each picture, then the pictures themselves.
func pack(pngs [][]byte) []byte {
	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	write([3]uint16{0, 1, uint16(len(pngs))})
	offset := 6 + 16*len(pngs)
	for i, data := range pngs {
		// Width and height are a byte each, and 0 stands for 256.
		dim := uint8(sizes[i] % 256)
		write([4]uint8{dim, dim, 0, 0})
		write([2]uint16{1, 32})
		write([2]uint32{uint32(len(data)), uint32(offset)})
		offset += len(data)
	}
	for _, data := range pngs {
		out.Write(data)
	}
	return out.Bytes()
}
