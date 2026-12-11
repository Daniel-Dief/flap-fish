package main

type rect struct {
	x, y, w, h float32
}

func (a rect) intersects(b rect) bool {
	return a.x < b.x+b.w &&
		a.x+a.w > b.x &&
		a.y < b.y+b.h &&
		a.y+a.h > b.y
}
