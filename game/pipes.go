package game

import (
	"image/color"
	"math/rand/v2"

	"flapfish/config"
	"flapfish/geom"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var pipeColor = color.RGBA{255, 255, 255, 255}

// Pipe representa um par de obstáculos superiores e inferiores.
type Pipe struct {
	y   int32
	x   int32
	cfg config.Settings
}

func genPipe(cfg config.Settings) Pipe {
	maxY := int32(cfg.ScreenH) - cfg.PipeSpaceSize
	if maxY <= 0 {
		maxY = 1
	}

	return Pipe{
		y:   rand.Int32N(maxY),
		x:   int32(cfg.ScreenW),
		cfg: cfg,
	}
}

func (p Pipe) bounds() []geom.Rect {
	bottomY := float32(p.y + p.cfg.PipeSpaceSize)

	return []geom.Rect{
		{X: float32(p.x), Y: 0, W: p.cfg.PipeWidth, H: float32(p.y)},
		{X: float32(p.x), Y: bottomY, W: p.cfg.PipeWidth, H: float32(p.cfg.ScreenH) - bottomY},
	}
}

func (p Pipe) display(screen *ebiten.Image) {
	topY := float32(p.y)
	bottomY := float32(p.y + p.cfg.PipeSpaceSize)

	vector.FillRect(screen, float32(p.x), 0, p.cfg.PipeWidth, topY, pipeColor, false)
	vector.FillRect(
		screen,
		float32(p.x),
		bottomY,
		p.cfg.PipeWidth,
		float32(p.cfg.ScreenH)-bottomY,
		pipeColor,
		false,
	)
}

func (p *Pipe) update() {
	p.x -= int32(p.cfg.PipeSpeed)
}

// pipeExtremes retorna os índices dos canos mais à esquerda e mais à direita.
func pipeExtremes(pipes []Pipe) (first, last int) {
	if len(pipes) == 0 {
		return 0, 0
	}

	first, last = 0, 0
	for i := 1; i < len(pipes); i++ {
		if pipes[i].x < pipes[first].x {
			first = i
		}
		if pipes[i].x > pipes[last].x {
			last = i
		}
	}

	return first, last
}
