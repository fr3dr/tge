package main

import (
	"github.com/fr3dr/tge"
)

var fps int = 30

func main() {
	renderer := tge.NewRenderer(fps)
	defer renderer.Close()
	renderer.HideCursor()

	x := 10
	y := 20
	i := 0
	running := true
	for running {
		renderer.StartRender()
		renderer.ClearBackground(tge.Default)
		i++
		
		if renderer.IsKeyPressed(tge.KeyEscape) {
			renderer.Close()
			running = false
			break
		}
		if renderer.IsKeyPressed(tge.KeyD) || renderer.IsKeyPressed(tge.KeyDown) {
			y += 1
		}
		if renderer.IsKeyPressed(tge.KeyE) || renderer.IsKeyPressed(tge.KeyUp) {
			y -= 1
		}
		if renderer.IsKeyPressed(tge.KeyS) || renderer.IsKeyPressed(tge.KeyLeft) {
			x -= 1
		}
		if renderer.IsKeyPressed(tge.KeyF) || renderer.IsKeyPressed(tge.KeyRight) {
			x += 1
		}

		renderer.DrawPixelRect(50, 0, 10, 10, tge.Red)
		renderer.DrawPixel(0, 0, tge.Green)
		renderer.DrawPixel(renderer.Width-1, 1, tge.Magenta)

		renderer.DrawPixelRect(x, y, 4, 4, tge.BrightMagenta)
		renderer.DrawPixelRect(i, 20, 8, 8, tge.BrightGreen)

		renderer.DrawText("Hello!", 53, 18, tge.BrightBlue, tge.Default)
		renderer.DrawPixel(50, 40, tge.Yellow)
		renderer.DrawPixel(53, 40, tge.Yellow)
		renderer.DrawPixel(53, 44, tge.Yellow)
		renderer.DrawPixel(54, 43, tge.Yellow)
		renderer.DrawPixel(52, 44, tge.Yellow)
		renderer.DrawPixel(51, 44, tge.Yellow)
		renderer.DrawPixel(50, 44, tge.Yellow)
		renderer.DrawPixel(49, 43,  tge.Yellow)

		renderer.DrawDebug()
		renderer.EndRender()
	}
}
