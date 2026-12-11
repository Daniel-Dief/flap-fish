package main

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const pipeWidth = 50

type Pipe struct {
	y      int32
	x      int32
	points uint32
}

func genPipe() Pipe {
	maxY := int32(screenH - pipeSpaceSize)

	y := rand.Int32N(maxY)

	return Pipe{
		y:      y,
		x:      int32(screenW),
		points: 1,
	}
}

func (self *Pipe) bounds() []rect {
	topH := float32(self.y)
	bottomY := float32(self.y) + float32(pipeSpaceSize)

	return []rect{
		{x: float32(self.x), y: 0, w: pipeWidth, h: topH},
		{x: float32(self.x), y: bottomY, w: pipeWidth, h: float32(screenH) - bottomY},
	}
}

func (self *Pipe) displayPipe(screen *ebiten.Image) {
	topPipeH := self.y
	bottomPipeH := screenH - int(topPipeH+int32(pipeSpaceSize))

	vector.FillRect(
		screen,
		float32(self.x),
		0,
		pipeWidth,
		float32(topPipeH),
		color.RGBA{255, 255, 255, 255},
		false,
	)

	vector.FillRect(
		screen,
		float32(self.x),
		float32(topPipeH+int32(pipeSpaceSize)),
		pipeWidth,
		float32(bottomPipeH),
		color.RGBA{255, 255, 255, 255},
		false,
	)
}

func (self *Pipe) update() {
	self.x = self.x - int32(pipeSpeed)
	if self.x < -50 {
		*self = genPipe()
	}
}
