package shapes

import (
	"fmt"
	"math"
)

// Shape describes a geometric shape that has an area and a perimeter.
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	semiperimeter := t.Perimeter() / 2
	product := semiperimeter *
		(semiperimeter - t.SideA) *
		(semiperimeter - t.SideB) *
		(semiperimeter - t.SideC)

	if product <= 0 {
		return 0
	}

	return math.Sqrt(product)
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

// RunDemo prints one example of every supported shape.
func RunDemo() {
	allShapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, shape := range allShapes {
		fmt.Printf("%-10s area: %5.2f  perimeter: %5.2f\n",
			shapeName(shape), shape.Area(), shape.Perimeter())
	}
}

func shapeName(shape Shape) string {
	switch shape.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Shape"
	}
}
