package game

import (
	"fmt"
	"image/color"
	"slices"
	"time"

	"flapfish/config"
	"flapfish/helpers"
	"flapfish/neural"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const maxSurvivalTime = time.Minute

var generation int32 = 1

type Game struct {
	cfg            config.Settings
	player         Player
	pipes          []Pipe
	individuals    []Aliquis
	bestIndividual Aliquis
	hasBest        bool
	finish         bool
	isTraining     bool
	startedAt      time.Time
}

func New(cfg config.Settings, isTraining bool) (*Game, error) {
	g := &Game{
		cfg:        cfg,
		pipes:      []Pipe{},
		isTraining: isTraining,
		startedAt:  time.Now(),
	}

	if !isTraining {
		player, err := genPlayer(cfg)
		if err != nil {
			return nil, err
		}
		g.player = player
		return g, nil
	}

	first := neural.LoadNetwork()

	aliquis, err := genAliquis(g.cfg, first)

	if err != nil {
		return nil, err
	}

	g.bestIndividual = aliquis

	for range cfg.PopulationSize {
		aliquis, err := genAliquis(cfg, g.bestIndividual.network)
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

	if len(args) > 1 && args[1] == neural.ScoreGraphArg {
		return neural.RunScoreGraph()
	}

	if len(args) > 1 && args[1] == "clear" {
		return neural.ClearRegistres()
	}

	isTraining := len(args) > 1 && args[1] == "train"

	game, err := New(cfg, isTraining)
	if err != nil {
		return err
	}

	trueH := cfg.ScreenH
	if isTraining {
		trueH += 200
		if err := neural.StartScoreGraph(); err != nil {
			fmt.Println("não foi possível abrir a janela do gráfico:", err)
		}
	}

	ebiten.SetWindowSize(cfg.ScreenW, trueH)
	ebiten.SetWindowTitle("Flap-Fish")

	return ebiten.RunGame(game)
}

func (g *Game) collides(p *Player) (bool, int32) {
	player := p.bounds()

	if player.Y <= 0 || player.Y >= float32(g.cfg.ScreenH)-player.H {
		return true, helpers.DIED_BORDERS
	}

	for _, pipe := range g.pipes {
		if slices.ContainsFunc(pipe.bounds(), player.Intersects) {
			if int32(player.Y) >= pipe.y && int32(player.Y) <= pipe.y+g.cfg.PipeSpaceSize {
				return true, helpers.DIED_MID_PIPE_COLISION
			} else {
				return true, helpers.DIED_PIPE_COLISION
			}
		}
	}

	return false, 0
}

func (g *Game) reset() error {
	g.finish = false
	g.pipes = []Pipe{}
	g.startedAt = time.Now()

	if !g.isTraining {
		player, err := genPlayer(g.cfg)
		if err != nil {
			return err
		}
		g.player = player
		return nil
	}

	g.selectBest()
	neural.SaveScore(g.bestIndividual.avatar.score, generation)
	generation++

	for i := range g.individuals {
		aliquis, err := genAliquis(g.cfg, g.bestIndividual.network)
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

	neural.SaveNetwork(*g.bestIndividual.network)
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

func (g *Game) timedOut() bool {
	return !g.startedAt.IsZero() && time.Since(g.startedAt) >= maxSurvivalTime
}

func (g *Game) updatePlayer() {
	if g.timedOut() {
		g.finish = true
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.player.jump()
	}

	advancePlayer(&g.player)
	isDied, _ := g.collides(&g.player)

	if isDied {
		g.finish = true
		return
	}
}

func (g *Game) updateIndividuals() {
	alive := 0
	timedOut := g.timedOut()

	for i := range g.individuals {
		aliquis := &g.individuals[i]
		if aliquis.died {
			continue
		}

		if timedOut {
			aliquis.avatar.score += helpers.DIED_BY_TIME
			aliquis.died = true
			continue
		}

		aliquis.update(g.pipes, g.cfg)
		isDied, punish := g.collides(&aliquis.avatar)

		if isDied {
			aliquis.avatar.score += punish
			aliquis.died = true
			continue
		}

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
		networkNil := true
		for i := range g.individuals {
			if g.individuals[i].died {
				continue
			}

			displayFish(&g.individuals[i].avatar, screen)

			if networkNil {
				neural.DisplayGraph(screen, g.cfg.ScreenH, g.cfg.ScreenW, g.individuals[i].network)
				networkNil = false
			}
		}
	} else {
		displayFish(&g.player, screen)
	}

	for _, pipe := range g.pipes {
		pipe.display(screen)
	}

	if g.finish {
		ebitenutil.DebugPrintAt(screen, "Game Over! Press Space", g.cfg.ScreenW/2-50, g.cfg.ScreenH/2)
	}
}

func (g *Game) Layout(_, _ int) (int, int) {
	trueH := g.cfg.ScreenH
	if g.isTraining {
		trueH = g.cfg.ScreenH + 200
	}

	return g.cfg.ScreenW, trueH
}
