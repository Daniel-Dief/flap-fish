package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand/v2"
	"os"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	populationSize = 50
)

var (
	pipeSpawnRate float64
	mutationRate  float64
	screenW       int
	screenH       int
	gForce        int
	maxFallSpeed  int
	maxJumpForce  int
	pipeSpaceSize int
	pipeSpeed     int
	generation    = 0
)

type Game struct {
	player         Player
	pipe           Pipe
	individuals    [populationSize]Aliquis
	bestIndividual Aliquis
	finish         bool
	isTrainig      bool
}

func (g *Game) collides(p *Player) bool {
	player := p.bounds()

	if player.y <= 0 {
		return true
	}

	if player.y >= (float32(screenH) - player.h) {
		return true
	}

	return slices.ContainsFunc(g.pipe.bounds(), player.intersects)
}

func displayFish(p *Player, screen *ebiten.Image) {
	if p.imgSrc == nil {
		return
	}

	w := float64(p.imgSrc.Bounds().Dx())
	h := float64(p.imgSrc.Bounds().Dy())

	p.imgOptions.GeoM.Reset()
	p.imgOptions.GeoM.Translate(-w/2, -h/2)
	p.imgOptions.GeoM.Scale(playerScale, playerScale)
	p.imgOptions.GeoM.Rotate(float64(p.angle))
	p.imgOptions.GeoM.Translate(
		float64(p.x)+w*playerScale/2,
		float64(p.y)+h*playerScale/2,
	)

	screen.DrawImage(p.imgSrc, p.imgOptions)
}

func (g *Game) reset() {
	if !g.isTrainig {
		g.player = genPlayer()
	} else {
		g.getBestIndividuals()

		bestAliquis := g.bestIndividual
		n1 := bestAliquis.n1
		n2 := bestAliquis.n2

		f, err := os.OpenFile("results.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		if _, err := fmt.Fprintf(f, "%f;%f\n", n1, n2); err != nil {
			panic(err)
		}

		for i := 0; i <= populationSize-1; i++ {
			g.individuals[i] = genAliquis(n1, n2)
		}

		generation++
	}

	g.pipe = genPipe()
	g.finish = false
}

func (g *Game) Update() error {
	if g.finish {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) || g.isTrainig {
			g.reset()
		}

		return nil
	}

	// Player
	if !g.isTrainig {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.player.jump()
		}
		g.player.update()
		if g.collides(&g.player) {
			g.finish = true
		}
		g.player.getPoints(1)
	} else

	//Aliquis
	{
		contIsOver := 0
		for i := range g.individuals {
			aliquis := &g.individuals[i]

			if aliquis.died {
				contIsOver++
				continue
			}

			aliquis.update(g.pipe.y)

			if g.collides(&aliquis.avatar) {
				aliquis.died = true
				contIsOver++
				continue
			}

			aliquis.avatar.getPoints(1)
		}

		if contIsOver == populationSize {
			g.finish = true
		}
	}

	g.pipe.update()

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(
		color.RGBA{0, 0, 0, 255},
	)

	if g.isTrainig {
		for i := range g.individuals {
			displayFish(&g.individuals[i].avatar, screen)
		}
	} else {
		displayFish(&g.player, screen)
	}
	g.pipe.displayPipe(screen)

	if g.finish {
		ebitenutil.DebugPrintAt(screen, "Game Over! Press Space", screenW/2-70, screenH/2)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenW, screenH
}

func (g *Game) getBestIndividuals() {
	bestAliquis := g.individuals[0]

	for _, aliquis := range g.individuals {
		if bestAliquis.avatar.score < aliquis.avatar.score {
			bestAliquis = aliquis
		}
	}

	if g.bestIndividual.avatar.score < bestAliquis.avatar.score {
		g.bestIndividual = bestAliquis
	}
}

func main() {
	loadConfig()
	var (
		isTraining  bool
		player      Player
		individuals [populationSize]Aliquis
		pipe        Pipe
	)

	if len(os.Args) > 1 {
		isTraining = os.Args[1] == "train"
	}

	if !isTraining {
		player = genPlayer()
	} else {
		for i := 0; i <= populationSize-1; i++ {
			individuals[i] = genAliquis(rand.Float64()*0.01, rand.Float64()*0.01)
		}
	}

	pipe = genPipe()

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Flap-Bird")

	game := &Game{
		player:      player,
		pipe:        pipe,
		individuals: individuals,
		isTrainig:   isTraining,
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
