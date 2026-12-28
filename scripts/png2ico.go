//go:build ignore

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

// Box-filter the master image for each native icon size.
func resized(src image.Image, size int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/size, b.Min.X+(x+1)*b.Dx()/size
			y0, y1 := b.Min.Y+y*b.Dy()/size, b.Min.Y+(y+1)*b.Dy()/size
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if y1 <= y0 {
				y1 = y0 + 1
			}
			var r, g, bb, a, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					rr, gg, vv, aa := src.At(xx, yy).RGBA()
					r += uint64(rr)
					g += uint64(gg)
					bb += uint64(vv)
					a += uint64(aa)
					n++
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8((r/n + 128) / 257), uint8((g/n + 128) / 257), uint8((bb/n + 128) / 257), uint8((a/n + 128) / 257)})
		}
	}
	return out
}
func main() {
	if len(os.Args) != 3 {
		panic("usage: png2ico master.png icon.ico")
	}
	in, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(in)
	in.Close()
	if err != nil {
		panic(err)
	}
	if src.Bounds().Dx() != src.Bounds().Dy() {
		panic("square PNG required")
	}
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	images := make([][]byte, len(sizes))
	for i, size := range sizes {
		var buf bytes.Buffer
		if err = png.Encode(&buf, resized(src, size)); err != nil {
			panic(err)
		}
		images[i] = buf.Bytes()
	}
	var out bytes.Buffer
	write := func(v interface{}) {
		if err := binary.Write(&out, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	write(uint16(0))
	write(uint16(1))
	write(uint16(len(sizes)))
	offset := uint32(6 + 16*len(sizes))
	for i, size := range sizes {
		write(byte(size))
		write(byte(size))
		write(byte(0))
		write(byte(0))
		write(uint16(1))
		write(uint16(32))
		write(uint32(len(images[i])))
		write(offset)
		offset += uint32(len(images[i]))
	}
	for _, img := range images {
		out.Write(img)
	}
	if err = os.WriteFile(os.Args[2], out.Bytes(), 0644); err != nil {
		panic(err)
	}
	fmt.Printf("ICO: %d sizes, %d bytes\n", len(sizes), out.Len())
}
