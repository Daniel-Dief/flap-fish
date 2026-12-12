package main

import (
	"math"
	"math/rand/v2"
)

type Aliquis struct {
	avatar Player
	n1     float64
	n2     float64
	died   bool
}

func genAliquis(bestN1, bestN2 float64) Aliquis {
	minMutation := (mutationRate) * (-1)
	maxMutation := mutationRate

	n1Mutate := minMutation + rand.Float64()*(maxMutation-minMutation)
	n2Mutate := minMutation + rand.Float64()*(maxMutation-minMutation)

	n1 := bestN1 + n1Mutate
	n2 := bestN2 + n2Mutate

	return Aliquis{
		avatar: genPlayer(),
		n1:     n1,
		n2:     n2,
	}
}

func (self *Aliquis) willJump(pipeY int32) {
	if self.died {
		return
	}

	realPipeY := float64(pipeY) + float64(pipeSpaceSize/2)

	si1 := self.n1 * (float64(self.avatar.y) + (-realPipeY))

	if si1 > self.n2 {
		self.avatar.speed = self.avatar.speed - 20
	}
}

func getNextPipeY(pipes []Pipe, aliquisX int32) int32 {
	nextPipeX := int32(screenW)
	nextPipeY := int32(screenW)

	for _, pipe := range pipes {
		segPonto := pipe.x + pipeSpaceSize

		if aliquisX < segPonto && nextPipeX < segPonto {
			nextPipeX = segPonto
			nextPipeY = pipe.y
		}
	}

	return nextPipeY
}

func (self *Aliquis) update(pipes []Pipe) {
	self.avatar.speed = max(min(self.avatar.speed+gForce, int32(maxFallSpeed)), -int32(maxJumpForce))

	self.avatar.y = self.avatar.y + self.avatar.speed

	maxY := max(int32(screenH)-45, 0)

	self.avatar.angle = float32(
		math.Max(
			minAngle,
			math.Min(
				maxAngle,
				(float64(self.avatar.speed)+float64(maxJumpForce))/20+minAngle,
			),
		),
	)

	if self.avatar.y <= 0 {
		self.avatar.y = 0
	} else if self.avatar.y >= maxY {
		self.avatar.y = maxY
	}

	self.willJump(
		getNextPipeY(pipes, self.avatar.x),
	)
}
