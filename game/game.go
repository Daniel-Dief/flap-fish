package game

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"os"
	"slices"

	"flapfish/config"
	"flapfish/neural"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const resultsFile = "results.csv"

type Game struct {
	cfg            config.Settings
	player         Player
	pipes          []Pipe
	individuals    []Aliquis
	bestIndividual Aliquis
	hasBest        bool
	finish         bool
	isTraining     bool
}

func New(cfg config.Settings, isTraining bool) (*Game, error) {
	g := &Game{
		cfg:        cfg,
		pipes:      []Pipe{},
		isTraining: isTraining,
	}

	if !isTraining {
		player, err := genPlayer(cfg)
		if err != nil {
			return nil, err
		}
		g.player = player
		return g, nil
	}

	for range cfg.PopulationSize {
		aliquis, err := genAliquis(cfg, rand.Float64()*0.01, rand.Float64()*0.01)
		if err != nil {
			return nil, err
		}
		g.individuals = append(g.individuals, aliquis)
	}

	return g, nil
}

func Run(args []string) error {
	cfg, err := config.Load(".env")
	if err != nil {
		return err
	}

	isTraining := len(args) > 1 && args[1] == "train"

	game, err := New(cfg, isTraining)
	if err != nil {
		return err
	}

	trueH := cfg.ScreenH
	if isTraining {
		trueH += 200
	}

	ebiten.SetWindowSize(cfg.ScreenW, trueH)
	ebiten.SetWindowTitle("Flap-Fish")

	return ebiten.RunGame(game)
}

func (g *Game) collides(p *Player) bool {
	player := p.bounds()

	if player.Y <= 0 || player.Y >= float32(g.cfg.ScreenH)-player.H {
		return true
	}

	for _, pipe := range g.pipes {
		if slices.ContainsFunc(pipe.bounds(), player.Intersects) {
			return true
		}
	}

	return false
}

func (g *Game) reset() error {
	g.finish = false
	g.pipes = []Pipe{}

	if !g.isTraining {
		player, err := genPlayer(g.cfg)
		if err != nil {
			return err
		}
		g.player = player
		return nil
	}

	g.selectBest()

	if err := recordResult(g.bestIndividual); err != nil {
		return err
	}

	for i := range g.individuals {
		aliquis, err := genAliquis(g.cfg, g.bestIndividual.n1, g.bestIndividual.n2)
		if err != nil {
			return err
		}
		g.individuals[i] = aliquis
	}

	return nil
}

func (g *Game) selectBest() {
	if len(g.individuals) == 0 {
		return
	}

	best := g.individuals[0]
	for _, aliquis := range g.individuals {
		if aliquis.avatar.score > best.avatar.score {
			best = aliquis
		}
	}

	if !g.hasBest || best.avatar.score > g.bestIndividual.avatar.score {
		g.bestIndividual = best
		g.hasBest = true
	}
}

func recordResult(aliquis Aliquis) error {
	file, err := os.OpenFile(resultsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("abrir %s: %w", resultsFile, err)
	}
	defer file.Close()

	if _, err := fmt.Fprintf(file, "%f;%f\n", aliquis.n1, aliquis.n2); err != nil {
		return fmt.Errorf("escrever %s: %w", resultsFile, err)
	}

	return nil
}

func (g *Game) Update() error {
	if g.finish {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) || g.isTraining {
			return g.reset()
		}
		return nil
	}

	if g.isTraining {
		g.updateIndividuals()
	} else {
		g.updatePlayer()
	}

	g.updatePipes()

	return nil
}

func (g *Game) updatePlayer() {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.player.jump()
	}

	advancePlayer(&g.player)

	if g.collides(&g.player) {
		g.finish = true
		return
	}

	g.player.getPoints(1)
}

func (g *Game) updateIndividuals() {
	alive := 0

	for i := range g.individuals {
		aliquis := &g.individuals[i]
		if aliquis.died {
			continue
		}

		aliquis.update(g.pipes)

		if g.collides(&aliquis.avatar) {
			aliquis.died = true
			continue
		}

		aliquis.avatar.getPoints(1)
		alive++
	}

	if alive == 0 {
		g.finish = true
	}
}

func (g *Game) updatePipes() {
	for i := range g.pipes {
		g.pipes[i].update()
	}

	if len(g.pipes) == 0 {
		g.pipes = append(g.pipes, genPipe(g.cfg))
		return
	}

	if len(g.pipes) >= g.cfg.MaxPipeAmount {
		return
	}

	first, last := pipeExtremes(g.pipes)
	if g.cfg.ScreenW-int(g.pipes[last].x) <= g.cfg.PipeSpawnDistance {
		return
	}

	next := genPipe(g.cfg)
	if g.pipes[first].x < 0 {
		g.pipes[first] = next
		return
	}

	g.pipes = append(g.pipes, next)
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 0, 255})

	if g.isTraining {
		for i := range g.individuals {
			displayFish(&g.individuals[i].avatar, screen)
		}
		neural.DisplayGraph(screen, g.cfg.ScreenH, g.cfg.ScreenW)
	} else {
		displayFish(&g.player, screen)
	}

	for _, pipe := range g.pipes {
		pipe.display(screen)
	}

	if g.finish {
		ebitenutil.DebugPrintAt(screen, "Game Over! Press Space", g.cfg.ScreenW/2, g.cfg.ScreenH/2)
	}
}

func (g *Game) Layout(_, _ int) (int, int) {
	trueH := g.cfg.ScreenH
	if g.isTraining {
		trueH = g.cfg.ScreenH + 200
	}

	return g.cfg.ScreenW, trueH
}
