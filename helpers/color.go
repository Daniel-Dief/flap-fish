package helpers

import (
	"image/color"
	"math/rand/v2"
)

func RandomColor() color.RGBA {
	return color.RGBA{
		R: uint8(rand.UintN(255) + 1),
		G: uint8(rand.UintN(255) + 1),
		B: uint8(rand.UintN(255) + 1),
		A: 255,
	}
}
