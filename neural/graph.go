package neural

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DisplayGraph(screen *ebiten.Image, graphY, width int, network *Network) {
	vector.FillRect(screen, 0, float32(graphY), float32(width), 200, color.RGBA{18, 18, 24, 255}, false)

	ix := float32(50)
	hx := float32(width / 2)
	ox := float32(width - 50)

	iy := [3]float32{}
	for i := range network.inputs {
		iy[i] = float32(graphY+20) + float32(i+1)*(160/float32(len(network.inputs)+1))
	}
	hy := [2]float32{}
	for i := range network.neurons {
		hy[i] = float32(graphY+20) + float32(i+1)*(160/float32(len(network.neurons)+1))
	}
	oy := [1]float32{}
	for i := range network.outputs {
		oy[i] = float32(graphY+20) + float32(i+1)*(160/float32(len(network.outputs)+1))
	}

	// Conexões: entradas -> neurônios
	for h := range network.neurons {
		for i := range network.inputs {
			w := network.synapse[0][h*len(network.inputs)+i].weight
			line := color.RGBA{120, 220, 140, 180}
			if w < 0 {
				line = color.RGBA{220, 100, 100, 180}
			}
			vector.StrokeLine(screen, ix, iy[i], hx, hy[h], 2, line, false)
		}
	}

	// Conexões: neurônios -> saídas
	for o := range network.outputs {
		for h := range network.neurons {
			w := network.synapse[1][o*len(network.neurons)+h].weight
			line := color.RGBA{120, 220, 140, 180}
			if w < 0 {
				line = color.RGBA{220, 100, 100, 180}
			}
			vector.StrokeLine(screen, hx, hy[h], ox, oy[o], 2, line, false)
		}
	}

	face := text.NewGoXFace(bitmapfont.Face)
	drawNode := func(x, y float32, v float64) {
		fill := color.RGBA{0, 0, 0, 255}
		txt := color.RGBA{255, 255, 255, 255}
		if v >= 0.5 {
			fill = color.RGBA{255, 255, 255, 255}
			txt = color.RGBA{0, 0, 0, 255}
		}
		vector.FillCircle(screen, x, y, 14, fill, false)
		vector.StrokeCircle(screen, x, y, 14, 2, color.RGBA{240, 240, 240, 255}, false)

		label := fmt.Sprintf("%.2f", v)
		w, h := text.Measure(label, face, 0)
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x)-w/2, float64(y)-h/2)
		op.ColorScale.ScaleWithColor(txt)
		text.Draw(screen, label, face, op)
	}

	// Entradas
	for i := range network.inputs {
		drawNode(ix, iy[i], network.inputs[i].value)
	}

	// Neurônios
	for i := range network.neurons {
		drawNode(hx, hy[i], network.neurons[i].value)
	}

	// Saídas
	for i := range network.outputs {
		drawNode(ox, oy[i], network.outputs[i].value)
	}
}
