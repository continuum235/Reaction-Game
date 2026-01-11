package main

import (
	//"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	//"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// Game implements ebiten.Game interface.


type Game struct{
	circleSpeed pos
	Mode Mode
	intialSpeed int
	acc int 
}

type pos struct{
	x int 
	y int 
}

// making the screen in square shape 
const (
	screenHeight = 640
	screenWidth = 640
	squaresize = 100
)

const (
	ModeTitle Mode = iota
	ModeGame
	ModeGameOver
)
type Mode int 

func (g *Game) isKeyJustPressed(key ebiten.Key) bool {
	if inpututil.IsKeyJustPressed(key) {
		return true
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	return false
}

// Update proceeds the game state.
// Update is called every tick (1/60 [s] by default).
func (g *Game) Update() error {
    // Write your game's logical update.
	// fmt.Print("Update")

	switch g.Mode{
	case ModeTitle:
		g.circleSpeed.x = 0
		g.circleSpeed.y = screenWidth/2
		if g.isKeyJustPressed(ebiten.KeySpace){
			g.Mode = ModeGame
		}
	case ModeGame:
	if g.isKeyJustPressed(ebiten.KeySpace) {
		if g.circleSpeed.x < (screenWidth/2+20) &&
			g.circleSpeed.x > (screenWidth/2-20) {

			g.intialSpeed += g.acc
		} else {
			g.Mode = ModeGameOver
		}
	} else {
		g.circleSpeed.x += g.intialSpeed
		g.circleSpeed.y = screenWidth / 2

		// ball resets to screen again
		if g.circleSpeed.x > screenWidth {
			g.circleSpeed.x = 0
		}
	}

	case ModeGameOver:
		g.circleSpeed.x = g.circleSpeed.x
		g.circleSpeed.y = screenWidth/2
		if g.isKeyJustPressed((ebiten.KeySpace)){
			g.intialSpeed = 1
			g.circleSpeed.x = 0
			g.Mode = ModeGame
		}

	}	
    return nil
}

// Draw draws the game screen.
// Draw is called every frame (typically 1/60[s] for 60Hz display).
func (g *Game) Draw(screen *ebiten.Image) {
	// fmt.Println("Draw") 
	ebitenutil.DebugPrint(screen,"Reaction game")

	square := ebiten.NewImage(squaresize,squaresize)
	square.Fill(color.Opaque)
	options:= &ebiten.DrawImageOptions{}
	// Its 270 by 270
	options.GeoM.Translate((screenHeight - squaresize)/2,(screenWidth- squaresize)/2)
	screen.DrawImage(square,options)

	//taking it in the middle row 
	vector.DrawFilledCircle(screen,float32(g.circleSpeed.x),float32(g.circleSpeed.y),30,color.RGBA{255, 0, 0, 255},false)
}

// Layout takes the outside size (e.g., the window size) and returns the (logical) screen size.
// If you don't have to adjust the screen size with the outside size, just return a fixed size.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
    return screenHeight,screenWidth
}

func main() {
    game := &Game{
		intialSpeed: 1,
		acc: 2,
	}
    // Specify the window size as you like. Here, a doubled size is specified.
    ebiten.SetWindowSize(screenHeight,screenWidth)
    ebiten.SetWindowTitle("Reaction Time")
    // Call ebiten.RunGame to start your game loop.
    if err := ebiten.RunGame(game); err != nil {
        log.Fatal(err)
    }
}