package game

import (
	"flapfish/config"
	"flapfish/neural"
)

type Aliquis struct {
	avatar  Player
	network *neural.Network
	died    bool
}

func genAliquis(cfg config.Settings, bestNeural *neural.Network) (Aliquis, error) {
	avatar, err := genPlayer(cfg)
	if err != nil {
		return Aliquis{}, err
	}

	network := neural.GenNetwork(bestNeural, cfg.MutationTax, cfg.MutationChance)

	return Aliquis{
		avatar:  avatar,
		network: network,
		died:    false,
	}, nil
}

func (a *Aliquis) jump() {
	if a.died {
		return
	}

	a.avatar.speed -= jumpImpulse
}

func nextPipeCord(x int32, pipes []Pipe) (int32, int32) {
	var nextY int32
	nextX := x * 2

	for _, pipe := range pipes {
		if pipe.x >= x && pipe.x < nextX {
			nextX = pipe.x
			nextY = pipe.y
		}
	}

	return nextX, nextY
}

func (a *Aliquis) update(pipes []Pipe, cfg config.Settings) {
	advancePlayer(&a.avatar)
	pipeX, pipeY := nextPipeCord(a.avatar.x, pipes)
	fishY := a.avatar.y

	e1 := normalizeValue(float64(pipeX), 0, float64(cfg.ScreenW))
	e2 := normalizeValue(float64(pipeY), 0, float64(cfg.ScreenH))
	e3 := normalizeValue(float64(fishY), 0, float64(cfg.ScreenH))

	inputs := [3]float64{e1, e2, e3}
	a.network.Update(inputs)

	outputs := a.network.OutPuts()

	if outputs[0] == true {
		a.jump()
	}
}

func normalizeValue(x, xMin, xMax float64) float64 {
	return max(0, min(1, (x-xMin)/(xMax-xMin)))
}
