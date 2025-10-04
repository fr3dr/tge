package main

import (
	"fmt"
	"math/rand"

	"github.com/fr3dr/tge"
)

type Metaball struct {
	x         float64
	y         float64
	yspeedmod float64
	xspeedmod float64
	sizemod   float64
}

func main() {
	renderer := tge.NewRenderer(30)
	renderer.HideCursor()

	var metaballs []Metaball
	ballCount := 8
	ballSize := 100.0
	ballSpeed := 1.0

	drawHints := true

	for range ballCount {
		metaballs = append(metaballs, makeMetaball(renderer))
	}

	for {
		if renderer.IsKeyPressed(tge.KeyQ) {
			drawHints = !drawHints
		}
		if renderer.IsKeyPressed(tge.KeyW) {
			ballCount++
			metaballs = append(metaballs, makeMetaball(renderer))
		}
		if renderer.IsKeyPressed(tge.KeyS) {
			ballCount--
			metaballs = metaballs[:len(metaballs)-1]
		}
		if renderer.IsKeyPressed(tge.KeyE) {
			ballSpeed += 0.05
		}
		if renderer.IsKeyPressed(tge.KeyD) {
			ballSpeed -= 0.05
		}
		if renderer.IsKeyPressed(tge.KeyR) {
			ballSize += 10
		}
		if renderer.IsKeyPressed(tge.KeyF) {
			ballSize -= 10
		}

		for i := range metaballs {
			metaballs[i].x += ballSpeed * metaballs[i].xspeedmod
			metaballs[i].y += ballSpeed * metaballs[i].yspeedmod
			if metaballs[i].x < 0 {
				metaballs[i].xspeedmod = -metaballs[i].xspeedmod
				metaballs[i].x = 0
			}
			if metaballs[i].x > float64(renderer.Width) {
				metaballs[i].xspeedmod = -metaballs[i].xspeedmod
				metaballs[i].x = float64(renderer.Width)
			}
			if metaballs[i].y < 0 {
				metaballs[i].yspeedmod = -metaballs[i].yspeedmod
				metaballs[i].y = 0
			}
			if metaballs[i].y > float64(renderer.Height*2) {
				metaballs[i].yspeedmod = -metaballs[i].yspeedmod
				metaballs[i].y = float64(renderer.Height * 2)
			}
		}

		renderer.StartRender()
		renderer.ClearBackground(tge.Default)

		for x := range renderer.Width {
			for y := range renderer.Height * 2 {
				sum := 0.0
				for _, v := range metaballs {
					sum += metaball(x, y, int(v.x), int(v.y), ballSize*v.sizemod)
				}
				if sum >= 1 {
					renderer.DrawPixel(x, y, tge.Yellow)
				}
			}
		}

		if drawHints {
			renderer.DrawPixelRect(0, renderer.Height*2-2, renderer.Width, 2, tge.Black)
			renderer.DrawText(fmt.Sprintf("Ammount [w/s]: %d", ballCount), 0, renderer.Height-1, tge.BrightGreen, tge.Black)
			renderer.DrawText(fmt.Sprintf("Speed [e/d]: %.2f", ballSpeed), 24, renderer.Height-1, tge.BrightGreen, tge.Black)
			renderer.DrawText(fmt.Sprintf("Size [r/f]: %.0f", ballSize), 48, renderer.Height-1, tge.BrightGreen, tge.Black)
			renderer.DrawText("Toggle hints: q", 70, renderer.Height-1, tge.BrightGreen, tge.Black)
		}

		renderer.EndRender()
	}
}

func makeMetaball(renderer *tge.Renderer) Metaball {
	return Metaball{
		x:         float64(rand.Intn(renderer.Width)),
		y:         float64(rand.Intn(renderer.Height * 2)),
		xspeedmod: float64(rand.Intn(15))/10 + 0.5,
		yspeedmod: float64(rand.Intn(15))/10 + 0.5,
		sizemod:   float64(rand.Intn(15))/10 + 0.5,
	}
}

func metaball(x1 int, y1 int, x2 int, y2 int, size float64) float64 {
	return size / float64((x1-x2)*(x1-x2)+(y1-y2)*(y1-y2))
}
