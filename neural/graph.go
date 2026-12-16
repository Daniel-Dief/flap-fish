package neural

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DisplayGraph(screen *ebiten.Image, graphY, width int) {
	network := firstNetwork()
	network.inputs[0].value = rand.Float64()
	network.inputs[1].value = rand.Float64()
	network.inputs[2].value = rand.Float64()
	network.neurons[0].value = rand.Float64()
	network.neurons[1].value = rand.Float64()
	network.outputs[0].value = rand.Float64()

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
			w := network.synapse[h*len(network.inputs)+i].weight
			line := color.RGBA{120, 220, 140, 180}
			if w < 0 {
				line = color.RGBA{220, 100, 100, 180}
			}
			vector.StrokeLine(screen, ix, iy[i], hx, hy[h], 2, line, false)
		}
	}

	// Conexões: neurônios -> saídas
	offset := len(network.inputs) * len(network.neurons)
	for o := range network.outputs {
		for h := range network.neurons {
			w := network.synapse[offset+o*len(network.neurons)+h].weight
			line := color.RGBA{120, 220, 140, 180}
			if w < 0 {
				line = color.RGBA{220, 100, 100, 180}
			}
			vector.StrokeLine(screen, hx, hy[h], ox, oy[o], 2, line, false)
		}
	}

	// Entradas
	for i := range network.inputs {
		v := network.inputs[i].value
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		c := uint8(v * 255)
		vector.FillCircle(screen, ix, iy[i], 10, color.RGBA{c, c, c, 255}, false)
		vector.StrokeCircle(screen, ix, iy[i], 10, 2, color.RGBA{240, 240, 240, 255}, false)
	}

	// Neurônios
	for i := range network.neurons {
		v := network.neurons[i].value
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		c := uint8(v * 255)
		vector.FillCircle(screen, hx, hy[i], 10, color.RGBA{c, c, c, 255}, false)
		vector.StrokeCircle(screen, hx, hy[i], 10, 2, color.RGBA{240, 240, 240, 255}, false)
	}

	// Saídas
	for i := range network.outputs {
		v := network.outputs[i].value
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		c := uint8(v * 255)
		vector.FillCircle(screen, ox, oy[i], 10, color.RGBA{c, c, c, 255}, false)
		vector.StrokeCircle(screen, ox, oy[i], 10, 2, color.RGBA{240, 240, 240, 255}, false)
	}
}
