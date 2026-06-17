package main

import (
	"image/color"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  = 64
	screenHeight = 32
	scale        = 12
)

var keyMap = map[ebiten.Key]byte{
	ebiten.Key1: 0x1, ebiten.Key2: 0x2, ebiten.Key3: 0x3, ebiten.Key4: 0xC,
	ebiten.KeyQ: 0x4, ebiten.KeyW: 0x5, ebiten.KeyE: 0x6, ebiten.KeyR: 0xD,
	ebiten.KeyA: 0x7, ebiten.KeyS: 0x8, ebiten.KeyD: 0x9, ebiten.KeyF: 0xE,
	ebiten.KeyZ: 0xA, ebiten.KeyX: 0x0, ebiten.KeyC: 0xB, ebiten.KeyV: 0xF,
}

type Game struct {
	cpu        *CPU
	ticker60Hz *time.Ticker
}

func (g *Game) Update() error {

	for ebitenKey, chip8Key := range keyMap {
		if ebiten.IsKeyPressed(ebitenKey) {
			g.cpu.Keypad[chip8Key] = 1
		} else {
			g.cpu.Keypad[chip8Key] = 0
		}
	}

	for i := 0; i < 10; i++ {
		g.cpu.Cycle()
	}

	select {
	case <-g.ticker60Hz.C:
		g.cpu.UpdateTimers()
	default:
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	for y := 0; y < screenHeight; y++ {
		for x := 0; x < screenWidth; x++ {
			if g.cpu.Display[x+y*screenWidth] == 1 {
				screen.Set(x, y, color.RGBA{0, 255, 0, 255})
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Por favor, forneça o caminho para uma ROM. Exemplo: go run . roms/pong.ch8")
	}
	romPath := os.Args[1]

	cpu := NewCPU()
	cpu.LoadROM(romPath)

	game := &Game{
		cpu:        cpu,
		ticker60Hz: time.NewTicker(time.Second / 60),
	}
	defer game.ticker60Hz.Stop()

	ebiten.SetWindowSize(screenWidth*scale, screenHeight*scale)
	ebiten.SetWindowTitle("Go CHIP-8 Emulator")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
