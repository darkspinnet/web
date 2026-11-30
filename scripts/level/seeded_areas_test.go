package main

import (
	"image"
	"image/color"
	"testing"
)

func TestRouteAreaTintPreservesSurfaceAndUsesNearestSection(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 7, 2))
	blue := color.RGBA{R: 30, G: 150, B: 170, A: 220}
	for x := 0; x < 7; x++ {
		source.SetRGBA(x, 0, blue)
	}
	got := tintRouteAreas(source, []routeAreaAnchor{
		{image.Pt(0, 0), "A"}, {image.Pt(3, 0), "B"}, {image.Pt(6, 0), "C"},
	})
	if got.RGBAAt(1, 0) != blue {
		t.Fatal("A must preserve the existing blue")
	}
	red, yellow := got.RGBAAt(3, 0), got.RGBAAt(5, 0)
	if red.R <= red.G || red.R <= red.B || yellow.R <= yellow.G || yellow.G <= yellow.B {
		t.Fatalf("expected red B and yellow C, got %v and %v", red, yellow)
	}
	for x := 0; x < 7; x++ {
		if got.RGBAAt(x, 0).A != blue.A || got.RGBAAt(x, 1).A != 0 {
			t.Fatal("tint changed the surface opacity or filled the exterior")
		}
	}
	if source.RGBAAt(3, 0) != blue {
		t.Fatal("tint mutated shared geometry")
	}
	neutral := tintRouteAreas(source, nil).RGBAAt(0, 0)
	if neutral.R != neutral.G || neutral.G != neutral.B {
		t.Fatalf("unassigned components should be neutral, got %v", neutral)
	}
}
