package main

import (
	"image/color"
	"log"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Player struct {
	y           int32
	x           int32
	speed       int32
	angle       float32
	playerColor color.RGBA
	imgOptions  *ebiten.DrawImageOptions
	imgSrc      *ebiten.Image
	score       uint32
}

const playerScale = 1

var (
	maxAngle = 0.5
	minAngle = -0.5
)

func genPlayer() Player {
	imgSrc, _, err := ebitenutil.NewImageFromFile("assets/player.png")
	if err != nil {
		log.Fatal(err)
	}

	playerColor := randomColor()

	imgOptions := &ebiten.DrawImageOptions{}
	imgOptions.ColorScale.ScaleWithColor(playerColor)

	return Player{
		y:           int32(screenH / 2),
		x:           int32(screenH/2) - 20,
		speed:       0,
		angle:       0,
		playerColor: playerColor,
		imgOptions:  imgOptions,
		imgSrc:      imgSrc,
	}
}

func randomColor() color.RGBA {
	r := rand.UintN(255) + 1
	g := rand.UintN(255) + 1
	b := rand.UintN(255) + 1

	return color.RGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: 255,
	}
}

func (self *Player) update() {
	self.speed = max(min(self.speed+int32(gForce), int32(maxFallSpeed)), -int32(maxJumpForce))

	self.y = self.y + self.speed

	maxY := max(int32(screenH)-45, 0)

	self.angle = float32(
		math.Max(
			minAngle,
			math.Min(
				maxAngle,
				(float64(self.speed)+float64(maxJumpForce))/20+minAngle,
			),
		),
	)

	if self.y <= 0 {
		self.y = 0
	} else if self.y >= maxY {
		self.y = maxY
	}
}

func (self *Player) bounds() rect {
	w := float32(self.imgSrc.Bounds().Dx()) * playerScale
	h := float32(self.imgSrc.Bounds().Dy()) * playerScale

	return rect{
		x: float32(self.x),
		y: float32(self.y),
		w: w,
		h: h,
	}
}

func (self *Player) getPoints(points uint32) {
	self.score += points
}

func (self *Player) jump() {
	self.speed = self.speed - 20
}
