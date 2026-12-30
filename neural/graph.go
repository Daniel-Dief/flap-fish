package neural

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"os/exec"

	"github.com/hajimehoshi/bitmapfont/v4"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScoreGraphArg = "graph"

	scoreGraphWidth  = 800
	scoreGraphHeight = 500
)

func DisplayGraph(screen *ebiten.Image, graphY, width int, network *Network) {
	vector.FillRect(screen, 0, float32(graphY), float32(width), 200, color.RGBA{18, 18, 24, 255}, false)

	ix := float32(50)
	hx := float32(width / 2)
	ox := float32(width - 50)

	iy := [3]float32{}
	for i := range network.Inputs {
		iy[i] = float32(graphY+20) + float32(i+1)*(160/float32(len(network.Inputs)+1))
	}
	hy := [2]float32{}
	for i := range network.Neurons {
		hy[i] = float32(graphY+20) + float32(i+1)*(160/float32(len(network.Neurons)+1))
	}
	oy := [1]float32{}
	for i := range network.Outputs {
		oy[i] = float32(graphY+20) + float32(i+1)*(160/float32(len(network.Outputs)+1))
	}

	// Conexões: entradas -> neurônios
	for h := range network.Neurons {
		for i := range network.Inputs {
			w := network.Synapse[0][h*len(network.Inputs)+i].Weight
			line := color.RGBA{120, 220, 140, 180}
			if w < 0 {
				line = color.RGBA{220, 100, 100, 180}
			}
			vector.StrokeLine(screen, ix, iy[i], hx, hy[h], 2, line, false)
		}
	}

	// Conexões: neurônios -> saídas
	for o := range network.Outputs {
		for h := range network.Neurons {
			w := network.Synapse[1][o*len(network.Neurons)+h].Weight
			line := color.RGBA{120, 220, 140, 180}
			if w < 0 {
				line = color.RGBA{220, 100, 100, 180}
			}
			vector.StrokeLine(screen, hx, hy[h], ox, oy[o], 2, line, false)
		}
	}

	face := text.NewGoXFace(bitmapfont.Face)
	drawNode := func(x, y float32, v float64) {
		fill := color.RGBA{0, 0, 0, 255}
		txt := color.RGBA{255, 255, 255, 255}
		if v >= 0.5 {
			fill = color.RGBA{255, 255, 255, 255}
			txt = color.RGBA{0, 0, 0, 255}
		}
		vector.FillCircle(screen, x, y, 14, fill, false)
		vector.StrokeCircle(screen, x, y, 14, 2, color.RGBA{240, 240, 240, 255}, false)

		label := fmt.Sprintf("%.2f", v)
		w, h := text.Measure(label, face, 0)
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x)-w/2, float64(y)-h/2)
		op.ColorScale.ScaleWithColor(txt)
		text.Draw(screen, label, face, op)
	}

	// Entradas
	for i := range network.Inputs {
		drawNode(ix, iy[i], network.Inputs[i].Value)
	}

	// Neurônios
	for i := range network.Neurons {
		drawNode(hx, hy[i], network.Neurons[i].Value)
	}

	// Saídas
	for i := range network.Outputs {
		drawNode(ox, oy[i], network.Outputs[i].Value)
	}
}

// ScoreGraph é a tela Ebiten que mostra a evolução da pontuação por geração,
// lida periodicamente de results.json.
type ScoreGraph struct {
	points  [][]int32
	loadErr error
	frame   int
}

func NewScoreGraph() *ScoreGraph {
	g := &ScoreGraph{}
	g.reload()
	return g
}

func (g *ScoreGraph) reload() {
	points, err := LoadScoreGraph()
	if err == nil {
		g.points = points
	}
	g.loadErr = err
}

func (g *ScoreGraph) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}

	// Atualiza a cada ~0,3s para acompanhar o treinamento em andamento.
	g.frame++
	if g.frame%20 == 0 {
		g.reload()
	}
	return nil
}

func (g *ScoreGraph) Layout(_, _ int) (int, int) {
	return scoreGraphWidth, scoreGraphHeight
}

// scoreBounds retorna o menor e o maior valor de pontuação registrado,
// preservando pontuações negativas. Sem dados válidos, retorna 0 e 0.
func scoreBounds(points [][]int32) (minScore, maxScore float64) {
	hasPoints := false
	for _, p := range points {
		if len(p) < 2 {
			continue
		}
		s := float64(p[1])
		if !hasPoints {
			minScore, maxScore, hasPoints = s, s, true
			continue
		}
		minScore = min(minScore, s)
		maxScore = max(maxScore, s)
	}
	return minScore, maxScore
}

func (g *ScoreGraph) Draw(screen *ebiten.Image) {
	bg := color.RGBA{18, 18, 24, 255}
	titleColor := color.RGBA{240, 240, 245, 255}
	muted := color.RGBA{140, 140, 160, 255}
	grid := color.RGBA{45, 45, 58, 255}
	axis := color.RGBA{120, 120, 140, 255}
	line := color.RGBA{120, 220, 140, 255}
	best := color.RGBA{255, 210, 90, 255}

	screen.Fill(bg)

	face := text.NewGoXFace(bitmapfont.Face)
	drawLabel := func(label string, x, y float64, c color.RGBA, center bool) {
		w, h := text.Measure(label, face, 0)
		op := &text.DrawOptions{}
		if center {
			x -= w / 2
			y -= h / 2
		}
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleWithColor(c)
		text.Draw(screen, label, face, op)
	}

	drawLabel("Progressão das Gerações", scoreGraphWidth/2, 28, titleColor, true)

	type scorePoint struct {
		gen   float64
		score float64
	}
	var valid []scorePoint
	var maxGen float64
	for _, p := range g.points {
		if len(p) < 2 {
			continue
		}
		sp := scorePoint{gen: float64(p[0]), score: float64(p[1])}
		valid = append(valid, sp)
		if sp.gen > maxGen {
			maxGen = sp.gen
		}
	}
	minScore, maxScore := scoreBounds(g.points)

	subtitle := fmt.Sprintf("Gerações: %d   Melhor pontuação: %.0f", len(valid), maxScore)
	drawLabel(subtitle, scoreGraphWidth/2, 52, muted, true)
	drawLabel("ESC ou Q para fechar", scoreGraphWidth/2, scoreGraphHeight-18, muted, true)

	const (
		left   = 70.0
		right  = scoreGraphWidth - 30.0
		top    = 80.0
		bottom = scoreGraphHeight - 55.0
	)
	plotW := right - left
	plotH := bottom - top

	genScale := max(1.0, maxGen)

	// A escala vertical acompanha o intervalo real das pontuações, incluindo negativas.
	scoreMin, scoreMax := minScore, maxScore
	if len(valid) == 0 {
		scoreMin, scoreMax = 0, 1
	} else if scoreMin == scoreMax {
		pad := max(1.0, math.Abs(scoreMax)*0.1)
		scoreMin -= pad
		scoreMax += pad
	}
	scoreRange := scoreMax - scoreMin
	showZero := len(valid) > 0 && scoreMin < 0 && scoreMax > 0

	scoreOf := func(t float64) float64 {
		return scoreMin + t*scoreRange
	}
	yOf := func(score float64) float64 {
		return bottom - ((score - scoreMin) / scoreRange) * plotH
	}
	drawRightLabel := func(label string, x, y float64, c color.RGBA) {
		w, h := text.Measure(label, face, 0)
		op := &text.DrawOptions{}
		op.GeoM.Translate(x-w, y-h/2)
		op.ColorScale.ScaleWithColor(c)
		text.Draw(screen, label, face, op)
	}

	const divisions = 5
	for i := 0; i <= divisions; i++ {
		t := float64(i) / divisions
		y := bottom - t*plotH
		vector.StrokeLine(screen, left, float32(y), right, float32(y), 1, grid, false)
		value := scoreOf(t)
		if !showZero || math.Abs(value) >= 0.5 {
			drawRightLabel(fmt.Sprintf("%.0f", value), left-10, y, muted)
		}

		x := left + t*plotW
		vector.StrokeLine(screen, float32(x), top, float32(x), bottom, 1, grid, false)
		drawLabel(fmt.Sprintf("%.0f", t*maxGen), x, bottom+16, muted, true)
	}

	vector.StrokeLine(screen, left, top, left, bottom, 2, axis, false)
	vector.StrokeLine(screen, left, bottom, right, bottom, 2, axis, false)
	drawLabel("Geração", (left+right)/2, bottom+38, muted, true)

	if showZero {
		yZero := yOf(0)
		zeroColor := color.RGBA{200, 200, 220, 255}
		vector.StrokeLine(screen, left, float32(yZero), right, float32(yZero), 2, zeroColor, false)
		drawRightLabel("0", left-10, yZero, zeroColor)
	}

	if len(valid) == 0 {
		msg := "Aguardando dados em results.json"
		if g.loadErr != nil {
			msg = "Erro ao ler results.json: " + g.loadErr.Error()
		}
		drawLabel(msg, (left+right)/2, (top+bottom)/2, muted, true)
		return
	}

	pointPos := func(sp scorePoint) (float32, float32) {
		x := left + (sp.gen/genScale)*plotW
		y := yOf(sp.score)
		return float32(x), float32(y)
	}

	for i := 1; i < len(valid); i++ {
		x1, y1 := pointPos(valid[i-1])
		x2, y2 := pointPos(valid[i])
		vector.StrokeLine(screen, x1, y1, x2, y2, 3, line, false)
	}

	bestIdx := 0
	for i, sp := range valid {
		if sp.score > valid[bestIdx].score {
			bestIdx = i
		}
	}

	for i, sp := range valid {
		x, y := pointPos(sp)
		c := line
		radius := float32(3.5)
		if i == bestIdx {
			c = best
			radius = 6
		}
		vector.FillCircle(screen, x, y, radius, c, false)
	}

	bx, by := pointPos(valid[bestIdx])
	label := fmt.Sprintf("Melhor: %.0f (geração %.0f)", valid[bestIdx].score, valid[bestIdx].gen)
	lx := bx
	if lx > right-150 {
		lx = right - 150
	}
	if lx < left+10 {
		lx = left + 10
	}
	ly := by - 18
	if ly < top+10 {
		ly = by + 18
	}
	drawLabel(label, float64(lx), float64(ly), best, false)
}

// RunScoreGraph inicia a janela Ebiten com o gráfico de progressão das gerações.
func RunScoreGraph() error {
	ebiten.SetWindowSize(scoreGraphWidth, scoreGraphHeight)
	ebiten.SetWindowTitle("Flap-Fish - Progressão das Gerações")
	return ebiten.RunGame(NewScoreGraph())
}

// StartScoreGraph abre o gráfico em outra janela (processo separado), que
// acompanha results.json enquanto o treinamento está em execução.
func StartScoreGraph() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	cmd := exec.Command(exe, ScoreGraphArg)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
