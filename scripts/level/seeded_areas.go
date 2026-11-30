package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/darkspinnet/darkspin/server/game"
	"github.com/darkspinnet/darkspin/server/sim"
	zonepopulation "github.com/darkspinnet/darkspin/server/zone/population"
)

type routeAreaAnchor struct {
	point   image.Point
	section string
}

// Route sections are assigned to authored encounter points, not navigation
// polygons. Extend the nearest point's section over the walkable surface of
// the same component; these colors are an approximate visual guide.
func colorSeededRouteAreas(levelMap *campaignMap, nav seededMapGeometry, director game.CampaignDirector, mapPath, slug string) error {
	anchors := make([][]routeAreaAnchor, len(nav.sections))
	for _, set := range director.MarkerSets {
		if strings.Contains(strings.ToLower(set.Name), "_ai_horde_") {
			continue
		}
		for _, marker := range set.Markers {
			if !marker.IsSpawnKindKnown || (marker.SpawnKind != 7 && marker.SpawnKind != 8) {
				continue
			}
			route := zonepopulation.Section(set.Name)
			if marker.IsSpawnSectionKnown {
				route = sim.DirectorRouteSection(marker.SpawnSectionType + 1)
			}
			section := zonepopulation.SectionLabel(route)
			if section != "A" && section != "B" && section != "C" {
				continue
			}
			component, point, ok := projectSeededMapPoint(nav, marker.Position)
			if ok {
				anchors[component] = append(anchors[component], routeAreaAnchor{point, section})
			}
		}
	}
	dir := filepath.Join(mapPath, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, info := range nav.sections {
		canvas := tintRouteAreas(nav.images[i], anchors[i])
		name := fmt.Sprintf("route-areas-%02d.png", info.ComponentID)
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		encodeErr := png.Encode(file, canvas)
		closeErr := file.Close()
		if encodeErr != nil {
			return encodeErr
		}
		if closeErr != nil {
			return closeErr
		}
		levelMap.Sections[i].ImageURL = "/maps/" + slug + "/" + name
	}
	return nil
}

func tintRouteAreas(source *image.RGBA, anchors []routeAreaAnchor) *image.RGBA {
	canvas := image.NewRGBA(source.Bounds())
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			pixel := source.RGBAAt(x, y)
			if pixel.A == 0 {
				continue
			}
			section, distance := "", int(^uint(0)>>1)
			for _, anchor := range anchors {
				dx, dy := x-anchor.point.X, y-anchor.point.Y
				if d := dx*dx + dy*dy; d < distance {
					section, distance = anchor.section, d
				}
			}
			// Keep A's original blue and preserve the original shading and alpha
			// in the other colors, including transparent exterior pixels.
			switch section {
			case "A":
			case "B":
				pixel = color.RGBA{R: uint8(min(255, int(pixel.G)*4/3)), G: uint8(int(pixel.G) * 3 / 4), B: uint8(int(pixel.G) * 3 / 4), A: pixel.A}
			case "C":
				pixel = color.RGBA{R: pixel.G, G: uint8(int(pixel.G) * 4 / 5), B: pixel.G / 5, A: pixel.A}
			default:
				gray := uint8(int(pixel.G) * 3 / 5)
				pixel = color.RGBA{R: gray, G: gray, B: gray, A: pixel.A}
			}
			if section != "A" {
				// RGBA stores premultiplied channels. Translucent boundary
				// strokes must stay below alpha to avoid PNG color wraparound.
				pixel.R = min(pixel.R, pixel.A)
				pixel.G = min(pixel.G, pixel.A)
				pixel.B = min(pixel.B, pixel.A)
			}
			canvas.SetRGBA(x, y, pixel)
		}
	}
	return canvas
}
