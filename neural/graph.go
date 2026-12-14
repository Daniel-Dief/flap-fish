package neural

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DisplayGraph(screen *ebiten.Image, y, width int) {
	vector.FillRect(
		screen,
		0,
		float32(y),
		float32(width),
		200,
		color.RGBA{255, 255, 255, 0},
		false,
	)

}
