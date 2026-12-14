package game

import (
	"testing"

	"flapfish/config"
)

func testSettings() config.Settings {
	return config.Settings{
		ScreenW:       1200,
		ScreenH:       600,
		PipeWidth:     50,
		PipeSpaceSize: 150,
	}
}

func TestSmokeNew(t *testing.T) {
	cfg, err := config.Load("../.env")
	if err != nil {
		t.Fatal(err)
	}

	for _, training := range []bool{false, true} {
		if _, err := New(cfg, training); err != nil {
			t.Fatalf("New(training=%v): %v", training, err)
		}
	}
}

func TestCollidesChecksEveryPipe(t *testing.T) {
	cfg := testSettings()
	img, err := loadPlayerImage()
	if err != nil {
		t.Fatal(err)
	}

	bounds := img.Bounds()
	w, h := float64(bounds.Dx()), float64(bounds.Dy())

	player := Player{
		imgSrc: img,
		cfg:    cfg,
		x:      int32(320 - w/2),
		y:      int32(200 - h/2),
	}

	g := &Game{
		cfg: cfg,
		pipes: []Pipe{
			{x: 100, y: 0, cfg: cfg},
			{x: 300, y: 0, cfg: cfg},
		},
	}

	if !g.collides(&player) {
		t.Fatal("a colisão com o segundo cano não foi detectada")
	}
}
