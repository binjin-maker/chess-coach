package main

import (
	"fmt"
	"image/png"
	"os"

	"kibitz/ui"
)

func main() {
	for _, s := range []int{256, 64, 48, 32, 24, 16} {
		c := ui.NewCanvas(float64(s), float64(s), 1)
		c.Logo(0, 0, float64(s))
		f, _ := os.Create(fmt.Sprintf("%s/icon%d.png", os.Args[1], s))
		png.Encode(f, c.Img)
		f.Close()
	}
}
