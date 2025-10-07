// volume calculator for 3D shapes
package volumecalculator

import "math"

// Volume() - интерфейс для 3D фигур, части фигуры для нахождения объема
type Shape3D interface {
	Volume() float64
}

// type Cube struct - структура для куба,  волюм - сторона куба
type Cube struct {
	Side float64
}

// func (c Cube) Volume() - функция для нахождения объема куба
func (c Cube) Volume() float64 {
	return math.Pow(c.Side, 3)
}

// type Sphere struct - структура для сферы, волюм - радиус сферы
type Sphere struct {
	Radius float64
}

// func (s Sphere) Volume() - функция для нахождения объема сферы
func (s Sphere) Volume() float64 {
	return (4.0 / 3.0) * math.Pi * math.Pow(s.Radius, 3)
}

// type Cylinder struct - структура для цилиндра, волюм - радиус и высота цилиндра
type Cylinder struct {
	Radius float64
	Height float64
}

// func (c Cylinder) - функция для нахождения объема цилиндра
func (c Cylinder) Volume() float64 {
	return math.Pi * math.Pow(c.Radius, 2) * c.Height
}
