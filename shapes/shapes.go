package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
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

func (c Circle) Perimeter() float64 {
	return c.Radius * math.Pi * 2
}

type Square struct {
	Side float64
}

func (sq Square) Area() float64 {
	return sq.Side * sq.Side
}

func (sq Square) Perimeter() float64 {
	return sq.Side * 4
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	val := p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC)
	if val < 0 {
		return 0
	}
	return math.Sqrt(val)
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func ShapeRun() {
	shapeList := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	fmt.Println("Shapes")
	for _, sh := range shapeList {
		var name string
		switch sh.(type) {
		case Rectangle:
			name = "Rectangle"
		case Circle:
			name = "Circle"
		case Square:
			name = "Square"
		case Triangle:
			name = "Triangle"
		default:
			name = fmt.Sprintf("%T", sh)
		}
		fmt.Printf("%-10s area: %.2f   perimeter: %.2f\n", name, sh.Area(), sh.Perimeter())
	}
}
