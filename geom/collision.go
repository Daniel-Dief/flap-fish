package geom

// Rect representa uma caixa de colisão alinhada aos eixos.
type Rect struct {
	X, Y, W, H float32
}

// Intersects informa se duas caixas se sobrepõem.
func (a Rect) Intersects(b Rect) bool {
	return a.X < b.X+b.W &&
		a.X+a.W > b.X &&
		a.Y < b.Y+b.H &&
		a.Y+a.H > b.Y
}
