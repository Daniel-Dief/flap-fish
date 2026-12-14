package game

import (
	"math/rand/v2"

	"flapfish/config"
)

// Aliquis é um indivíduo usado no modo de treinamento.
type Aliquis struct {
	avatar Player
	n1     float64
	n2     float64
	died   bool
}

func genAliquis(cfg config.Settings, bestN1, bestN2 float64) (Aliquis, error) {
	avatar, err := genPlayer(cfg)
	if err != nil {
		return Aliquis{}, err
	}

	return Aliquis{
		avatar: avatar,
		n1:     mutate(bestN1, cfg.MutationRate),
		n2:     mutate(bestN2, cfg.MutationRate),
	}, nil
}

func mutate(best, rate float64) float64 {
	return best + (rand.Float64()*2-1)*rate
}

func (a *Aliquis) willJump(pipeY int32) {
	if a.died {
		return
	}

	center := float64(pipeY) + float64(a.avatar.cfg.PipeSpaceSize)/2
	weightedInput := a.n1 * (float64(a.avatar.y) - center)

	if weightedInput > a.n2 {
		a.avatar.speed -= jumpImpulse
	}
}

func nextPipeY(cfg config.Settings, pipes []Pipe, x int32) int32 {
	nextX := int32(cfg.ScreenW) + int32(cfg.PipeWidth)
	nextY := int32(cfg.ScreenH / 2)

	for _, pipe := range pipes {
		if pipe.x >= x && pipe.x < nextX {
			nextX = pipe.x
			nextY = pipe.y
		}
	}

	return nextY
}

func (a *Aliquis) update(pipes []Pipe) {
	advancePlayer(&a.avatar)
	a.willJump(nextPipeY(a.avatar.cfg, pipes, a.avatar.x))
}
