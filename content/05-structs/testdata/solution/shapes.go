package shapes

import "math"

// Shape is anything that has an area.
type Shape interface {
	Area() float64
}

// Rectangle has a width and a height.
type Rectangle struct {
	Width  float64
	Height float64
}

// Area returns the rectangle's area.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter returns the distance around a rectangle.
func Perimeter(rectangle Rectangle) float64 {
	return 2 * (rectangle.Width + rectangle.Height)
}

// Circle has a radius.
type Circle struct {
	Radius float64
}

// Area returns the circle's area.
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Triangle has a base and a height.
type Triangle struct {
	Base   float64
	Height float64
}

// Area returns the triangle's area.
func (t Triangle) Area() float64 {
	return (t.Base * t.Height) * 0.5
}
