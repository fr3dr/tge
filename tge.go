package tge

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

var resetCode string = "\033[0m"

var upperPixel rune = '\u2580'
var lowerPixel rune = '\u2584'
var fullPixel rune = '\u2588'

// Foreground color codes
var foregroundCodes []string = []string{
	"\033[39m", // Default
	"\033[30m", // Black
	"\033[31m", // Red
	"\033[32m", // Green
	"\033[33m", // Yellow
	"\033[34m", // Blue
	"\033[35m", // Magenta
	"\033[36m", // Cyan
	"\033[37m", // White
	"\033[90m", // Bright Black
	"\033[91m", // Bright Red
	"\033[92m", // Bright Green
	"\033[93m", // Bright Yellow
	"\033[94m", // Bright Blue
	"\033[95m", // Bright Magenta
	"\033[96m", // Bright Cyan
	"\033[97m", // Bright White
}

// Background color codes
var backgroundCodes []string = []string{
	"\033[49m",  // Default
	"\033[40m",  // Black
	"\033[41m",  // Red
	"\033[42m",  // Green
	"\033[43m",  // Yellow
	"\033[44m",  // Blue
	"\033[45m",  // Magenta
	"\033[46m",  // Cyan
	"\033[47m",  // White
	"\033[100m", // Bright Black
	"\033[101m", // Bright Red
	"\033[102m", // Bright Green
	"\033[103m", // Bright Yellow
	"\033[104m", // Bright Blue
	"\033[105m", // Bright Magenta
	"\033[106m", // Bright Cyan
	"\033[107m", // Bright White
}

var (
	KeyEscape = []rune{27}
	KeyUp     = []rune{27, 65, 91}
	KeyDown   = []rune{27, 66, 91}
	KeyRight  = []rune{27, 67, 91}
	KeyLeft   = []rune{27, 68, 91}
	KeySpace  = []rune{' '}
	KeyA      = []rune{'a'}
	KeyB      = []rune{'b'}
	KeyC      = []rune{'c'}
	KeyD      = []rune{'d'}
	KeyE      = []rune{'e'}
	KeyF      = []rune{'f'}
	KeyG      = []rune{'g'}
	KeyH      = []rune{'h'}
	KeyI      = []rune{'i'}
	KeyJ      = []rune{'j'}
	KeyK      = []rune{'k'}
	KeyL      = []rune{'l'}
	KeyM      = []rune{'m'}
	KeyN      = []rune{'n'}
	KeyO      = []rune{'o'}
	KeyP      = []rune{'p'}
	KeyQ      = []rune{'q'}
	KeyR      = []rune{'r'}
	KeyS      = []rune{'s'}
	KeyT      = []rune{'t'}
	KeyU      = []rune{'u'}
	KeyV      = []rune{'v'}
	KeyW      = []rune{'w'}
	KeyX      = []rune{'x'}
	KeyY      = []rune{'y'}
	KeyZ      = []rune{'z'}
)

const (
	Default = iota
	Black
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White
	BrightBlack
	BrightRed
	BrightGreen
	BrightYellow
	BrightBlue
	BrightMagenta
	BrightCyan
	BrightWhite
)

type Character struct {
	Char       rune
	Foreground int
	Background int
}

type Renderer struct {
	Width  int
	Height int

	writer            *bufio.Writer
	characterArray    []Character
	oldCharacterArray []Character
	inputBuffer       map[rune]bool
	oldState          *term.State

	frameStart      time.Time
	frameTime       time.Duration
	targetFPS       int
	targetFrameTime time.Duration
}

// set fps to 0 to only update on input
func NewRenderer(fps int) *Renderer {
	// swap screen buffer
	fmt.Printf("\033[?1049h")

	width, height, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		log.Fatal(err)
	}

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		log.Fatal(err)
	}

	renderer := &Renderer{
		Width:             width,
		Height:            height,
		writer:            bufio.NewWriter(os.Stdout),
		characterArray:    make([]Character, width*height),
		oldCharacterArray: make([]Character, width*height),
		inputBuffer:       make(map[rune]bool, 256),
		oldState:          oldState,
	}

	if fps > 0 {
		renderer.targetFPS = fps
		renderer.targetFrameTime = time.Second / time.Duration(fps)
		go renderer.inputLoop()
	}

	renderer.handleResize()
	return renderer
}

func (r *Renderer) Close() {
	term.Restore(int(os.Stdin.Fd()), r.oldState)
	// swap screen buffer
	fmt.Printf("\033[?1049l")
	r.ShowCursor()
}

func (r *Renderer) StartRender() {
	r.frameStart = time.Now()
}

func (r *Renderer) EndRender() {
	for y := range r.Height {
		for x := range r.Width {
			i := r.Width*y + x
			character := r.characterArray[i]
			otherCharacter := r.oldCharacterArray[i]
			if character != otherCharacter {
				fmt.Fprintf(r.writer, "\033[%d;%dH%s%s%c%s", y+1, x+1, getForeground(character.Foreground), getBackground(character.Background), character.Char, resetCode)
			}
		}
	}

	r.writer.Flush()
	r.inputBuffer = make(map[rune]bool, 256)

	r.oldCharacterArray = make([]Character, r.Width*r.Height)
	copy(r.oldCharacterArray, r.characterArray)

	if r.targetFPS <= 0 {
		b := make([]byte, 1)
		os.Stdin.Read(b)
		for i := range b {
			char := rune(b[i])

			if char == 3 { // ctrl-c
				r.Close()
				os.Exit(0)
			}
			r.inputBuffer[char] = true
		}
	} else {
		r.frameTime = time.Since(r.frameStart)
		if r.frameTime < r.targetFrameTime {
			time.Sleep(r.targetFrameTime - r.frameTime)
		}
		r.frameTime = time.Since(r.frameStart)
	}
}

func (r *Renderer) ClearBackground(color int) error {
	character := Character{Char: ' ', Background: color}
	for y := range r.Height {
		for x := range r.Width {
			r.addRender(x, y, Default, character.Background, character.Char)
		}
	}
	return nil
}

func (r *Renderer) DrawText(text string, x int, y int, foreground int, background int) {
	for i, v := range text {
		if !r.inBounds(x+i, y) {
			return
		}
		r.addRender(x+i, y, foreground, background, v)
	}
}

func (r *Renderer) DrawPixel(x int, y int, color int) {
	charY := y / 2

	if !r.inBounds(x, charY) || y < 0 {
		return
	}

	character := Character{}
	otherChar := r.getCharacterArray(x, charY)
	character.Foreground = color
	character.Background = otherChar.Background
	if y%2 == 0 || y == 0 {
		character.Char = upperPixel
		if otherChar.Char == lowerPixel {
			character = otherChar
			character.Background = color
		}
	} else {
		character.Char = lowerPixel
		if otherChar.Char == upperPixel {
			character = otherChar
			character.Background = color
		}
	}

	r.addRender(x, charY, character.Foreground, character.Background, character.Char)
}

func (r *Renderer) DrawPixelRect(x int, y int, width int, height int, color int) {
	for j := range height {
		for i := range width {
			r.DrawPixel(x+i, y+j, color)
		}
	}
}

func (r *Renderer) DrawPixelRectOutline(x int, y int, width int, height int, color int) {
	for j := range height {
		r.DrawPixel(x, y+j, color)
		r.DrawPixel(x+width-1, y+j, color)
	}
	for i := range width {
		r.DrawPixel(x+i, y, color)
		r.DrawPixel(x+i, y+height-1, color)
	}
}

func (r *Renderer) DrawPixelLine(x1 int, y1 int, x2 int, y2 int, color int) {
	xDist := x2 - x1
	yDist := y2 - y1
	if xDist == 0 && yDist == 0 {
		r.DrawPixel(x1, y1, color)
		return
	}
	if xDist > 0 {
		xDist++
	} else if xDist < 0 {
		xDist--
	}
	if yDist > 0 {
		yDist++
	} else if yDist < 0 {
		yDist--
	}
	distance := int(math.Max(math.Abs(float64(xDist)), math.Abs(float64(yDist))))

	for i := range distance {
		r.DrawPixel(x1+i*xDist/distance, y1+i*yDist/distance, color)
	}
}

func (r *Renderer) DrawPixelCircle(x int, y int, radius int, color int) {
	size := 1 + radius*2
	for i := range size {
		for j := range size {
			xDist := i - radius
			yDist := j - radius
			distanceSquared := xDist*xDist + yDist*yDist
			radiusSquared := radius*radius + radius
			if distanceSquared < radiusSquared {
				r.DrawPixel(x+i-radius, y+j-radius, color)
			}
		}
	}
}

func (r *Renderer) DrawDebug() {
	if r.frameTime != 0 {
		r.DrawText(fmt.Sprintf("Frame Time: %v", r.frameTime), 0, 0, BrightGreen, Black)
		r.DrawText(fmt.Sprintf("FPS: %d", int(time.Second/r.frameTime)), 0, 1, BrightGreen, Black)
	}
	r.DrawText(fmt.Sprintf("Input: %v", r.inputBuffer), 0, 2, BrightGreen, Black)
}

func (r *Renderer) HideCursor() {
	fmt.Printf("\033[?25l")
}

func (r *Renderer) ShowCursor() {
	fmt.Printf("\033[?25h")
}

func (r *Renderer) IsKeyPressed(key []rune) bool {
	if len(r.inputBuffer) != len(key) {
		return false
	}
	for _, v := range key {
		if !r.inputBuffer[v] {
			return false
		}
	}
	return true
}

func (r *Renderer) inputLoop() {
	reader := bufio.NewReader(os.Stdin)
	b := make([]byte, 1)
	for {
		reader.Read(b)
		char := rune(b[0])

		// always handle ctrl-c
		if char == 3 {
			r.Close()
			os.Exit(0)
		}

		r.inputBuffer[char] = true
	}
}

func (r *Renderer) handleResize() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGWINCH)
	go func() {
		for range c {
			width, height, err := term.GetSize(int(os.Stdin.Fd()))
			if err != nil {
				log.Fatal(err)
			}
			r.Width = width
			r.Height = height
			r.characterArray = make([]Character, width*height)
			r.oldCharacterArray = make([]Character, width*height)
		}
	}()
}

func (r *Renderer) inBounds(x int, y int) bool {
	return x >= 0 && x < r.Width && y >= 0 && y < r.Height
}

func (r *Renderer) addRender(x int, y int, foreground int, background int, char rune) error {
	i := r.Width*y + x
	if !r.inBounds(x, y) || i >= len(r.characterArray) {
		return errors.New("out of bounds")
	}

	character := Character{Char: char, Foreground: foreground, Background: background}
	r.characterArray[i] = character
	return nil
}

func (r *Renderer) getCharacterArray(x int, y int) Character {
	i := r.Width*y + x
	if !r.inBounds(x, y) || i >= len(r.characterArray) {
		return Character{}
	}
	return r.characterArray[i]
}

func getForeground(color int) string {
	if color >= len(foregroundCodes) {
		return foregroundCodes[0]
	}
	return foregroundCodes[color]
}

func getBackground(color int) string {
	if color >= len(backgroundCodes) {
		return backgroundCodes[0]
	}
	return backgroundCodes[color]
}
