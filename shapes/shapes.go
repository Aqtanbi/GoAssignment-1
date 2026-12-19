package shapes

import (
	"math"
)

type Shapes interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Height + r.Width)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Square struct {
	side float64
}

func (sq Square) Area() float64 {
	return sq.side * sq.side
}

type Triangle struct {
	aSide float64
	bSide float64
	cSide float64
}

func (t Triangle) Area() float64 {
	var p float64 = (t.aSide + t.bSide + t.cSide) / 2
	return math.Sqrt(p * (p - t.aSide) * (p - t.bSide) * (p - t.cSide))
}
