package volumecalculator

import (
	"math"
	"testing"
)

// тк float64 то для точности сравнения до 4 знака после запятой
func almostEqual(a, b float64) bool {
	const epsilon = 0.0001
	return math.Abs(a-b) < epsilon
}

func TestCubeVolume(t *testing.T) {
	cube := Cube{Side: 3}
	expected := 27.0
	if !almostEqual(cube.Volume(), expected) {
		t.Errorf("Expected %.2f, got: %.2f", expected, cube.Volume())
	}
}

func TestSphereVolume(t *testing.T) {
	sphere := Sphere{Radius: 3}
	expected := (4.0 / 3.0) * math.Pi * math.Pow(3, 3)
	if !almostEqual(sphere.Volume(), expected) {
		t.Errorf("Expected %.2f, got: %.2f", expected, sphere.Volume())
	}
}

func TestCylinderVolume(t *testing.T) {
	cylinder := Cylinder{Radius: 3, Height: 5}
	expected := math.Pi * math.Pow(3, 2) * 5
	if !almostEqual(cylinder.Volume(), expected) {
		t.Errorf("Expected %.2f, got: %.2f", expected, cylinder.Volume())
	}
}
