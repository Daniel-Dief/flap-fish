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

var (
	// Layout
	screenW int
	screenH int

	// Speed Constants
	gForce       int32
	maxFallSpeed int64
	maxJumpForce int64

	// Pipe Config
	pipeWidth         float32
	pipeSpeed         int64
	pipeSpaceSize     int32
	pipeSpawnDistance int
	maxPipeAmount     int

	// Generation config
	mutationRate   float64
	populationSize int
	generation     = 0
)

type Game struct {
	player         Player
	pipes          []Pipe
	individuals    []Aliquis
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

	haveCollide := false

	for _, pipe := range g.pipes {
		haveCollide = slices.ContainsFunc(pipe.bounds(), player.intersects)
		break
	}

	return haveCollide
}

func displayFish(p *Player, screen *ebiten.Image) {
	if p.imgSrc == nil {
		return
	}

	w := float64(p.imgSrc.Bounds().Dx())
	h := float64(p.imgSrc.Bounds().Dy())

	p.imgOptions.GeoM.Reset()
	p.imgOptions.GeoM.Translate(-w/2, -h/2)
	p.imgOptions.GeoM.Rotate(float64(p.angle))
	p.imgOptions.GeoM.Translate(
		float64(p.x)+w,
		float64(p.y)+h,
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

	g.pipes = []Pipe{}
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

	// Aliquis
	{
		contIsOver := 0
		for i := range g.individuals {
			aliquis := &g.individuals[i]

			if aliquis.died {
				contIsOver++
				continue
			}

			aliquis.update(g.pipes)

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

	// Pipes
	for i := range len(g.pipes) {
		g.pipes[i].update()
	}

	if len(g.pipes) < maxPipeAmount && len(g.pipes) > 0 {
		firstPipeIndex := getFirstPipeIndex(g.pipes)
		lastPipeIndex := getLastPipeIndex(g.pipes)
		lastPipe := g.pipes[lastPipeIndex]

		if screenW-int(lastPipe.x) > pipeSpawnDistance {
			newPipe := genPipe()

			if g.pipes[firstPipeIndex].x < 0 {
				g.pipes[firstPipeIndex] = newPipe
			} else {
				g.pipes = append(g.pipes, genPipe())
			}
		}
	} else if len(g.pipes) == 0 {
		g.pipes = append(g.pipes, genPipe())
	}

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

	for _, pipe := range g.pipes {
		pipe.displayPipe(screen)
	}

	if g.finish {
		ebitenutil.DebugPrintAt(screen, "Game Over! Press Space", screenW/2, screenH/2)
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
		individuals []Aliquis
	)

	if len(os.Args) > 1 {
		isTraining = os.Args[1] == "train"
	}

	if !isTraining {
		player = genPlayer()
	} else {
		for _ = range populationSize {
			tempAliquis := genAliquis(rand.Float64()*0.01, rand.Float64()*0.01)
			individuals = append(individuals, tempAliquis)
		}
	}

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Flap-Fish")

	game := &Game{
		player:      player,
		pipes:       []Pipe{},
		individuals: individuals,
		isTrainig:   isTraining,
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
