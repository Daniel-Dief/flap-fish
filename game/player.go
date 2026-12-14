package game

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"sync"

	"flapfish/config"
	"flapfish/geom"
	"flapfish/helpers"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	maxAngle    = 0.5
	minAngle    = -0.5
	jumpImpulse = 20
)

//go:embed assets/player.png
var playerPNG []byte

var (
	playerImageOnce sync.Once
	playerImage     *ebiten.Image
	playerImageErr  error
)

// Player é o personagem controlado pelo jogador ou por um Aliquis.
type Player struct {
	y           int32
	x           int32
	speed       int32
	angle       float32
	playerColor color.RGBA
	imgOptions  *ebiten.DrawImageOptions
	imgSrc      *ebiten.Image
	score       uint32
	cfg         config.Settings
}

func genPlayer(cfg config.Settings) (Player, error) {
	imgSrc, err := loadPlayerImage()
	if err != nil {
		return Player{}, err
	}

	playerColor := helpers.RandomColor()
	imgOptions := &ebiten.DrawImageOptions{}
	imgOptions.ColorScale.ScaleWithColor(playerColor)

	// displayFish usa (x+w, y+h) como centro do sprite.
	bounds := imgSrc.Bounds()
	w, h := float64(bounds.Dx()), float64(bounds.Dy())

	return Player{
		y:           int32(float64(cfg.ScreenH)/2 - h),
		x:           int32(float64(cfg.ScreenW)/2 - w),
		playerColor: playerColor,
		imgOptions:  imgOptions,
		imgSrc:      imgSrc,
		cfg:         cfg,
	}, nil
}

// loadPlayerImage decodifica o sprite uma única vez, antes de RunGame iniciar.
func loadPlayerImage() (*ebiten.Image, error) {
	playerImageOnce.Do(func() {
		decoded, _, err := image.Decode(bytes.NewReader(playerPNG))
		if err != nil {
			playerImageErr = fmt.Errorf("decodificar sprite do jogador: %w", err)
			return
		}
		playerImage = ebiten.NewImageFromImage(decoded)
	})

	return playerImage, playerImageErr
}

func (p *Player) size() (float64, float64) {
	if p.imgSrc == nil {
		return 0, 0
	}

	bounds := p.imgSrc.Bounds()
	return float64(bounds.Dx()), float64(bounds.Dy())
}

// advancePlayer aplica gravidade, movimento e limites de tela.
func advancePlayer(p *Player) {
	p.speed = max(
		min(p.speed+p.cfg.GForce, int32(p.cfg.MaxFallSpeed)),
		-int32(p.cfg.MaxJumpForce),
	)
	p.y += p.speed

	_, h := p.size()
	// bounds() usa o canto superior esquerdo do sprite centralizado em (x+w, y+h).
	minY := -int32(h / 2)
	maxY := int32(float64(p.cfg.ScreenH) - 3*h/2)

	p.angle = float32(math.Max(
		minAngle,
		math.Min(
			maxAngle,
			(float64(p.speed)+float64(p.cfg.MaxJumpForce))/20+minAngle,
		),
	))

	switch {
	case p.y < minY:
		p.y = minY
	case p.y > maxY:
		p.y = maxY
	}
}

func (p *Player) bounds() geom.Rect {
	w, h := p.size()

	return geom.Rect{
		X: float32(p.x) + float32(w/2),
		Y: float32(p.y) + float32(h/2),
		W: float32(w),
		H: float32(h),
	}
}

func (p *Player) getPoints(points uint32) {
	p.score += points
}

func (p *Player) jump() {
	p.speed -= jumpImpulse
}

func displayFish(p *Player, screen *ebiten.Image) {
	if p.imgSrc == nil || p.imgOptions == nil {
		return
	}

	w, h := p.size()

	p.imgOptions.GeoM.Reset()
	p.imgOptions.GeoM.Translate(-w/2, -h/2)
	p.imgOptions.GeoM.Rotate(float64(p.angle))
	p.imgOptions.GeoM.Translate(float64(p.x)+w, float64(p.y)+h)

	screen.DrawImage(p.imgSrc, p.imgOptions)
}
