package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	frameWidth  = 640
	frameHeight = 480
	playerY     = frameHeight/2 + frameHeight/4 + frameHeight/8
	enemyY      = frameHeight/2 - frameHeight/4 - frameHeight/6

	_ GameMode = iota
	ModeStart
	ModePlaying
	ModePause
	ModeGameOver
	ModeWon

	Squid = iota
	Octopus
	Crab
	Ufo
)

var (
	playerImage   *ebiten.Image
	bulletImage   *ebiten.Image
	squidImage    *ebiten.Image
	crabImage     *ebiten.Image
	octopusImage  *ebiten.Image
	squidImage2   *ebiten.Image
	crabImage2    *ebiten.Image
	octopusImage2 *ebiten.Image
	ufoImage      *ebiten.Image
	deathImage    *ebiten.Image
	playerDeath1  *ebiten.Image
	playerDeath2  *ebiten.Image

	enemyBulletImage *ebiten.Image
	livesImage       *ebiten.Image
	pixelImage       *ebiten.Image
)

var (
	colorSquid        = color.NRGBA{0xe5, 0x8f, 0xb8, 0xff}
	colorCrab         = color.NRGBA{0x6f, 0xd3, 0xe8, 0xff}
	colorOctopus      = color.NRGBA{0xe0, 0xb3, 0x4a, 0xff}
	colorUfo          = color.NRGBA{0xd4, 0x56, 0x4a, 0xff}
	colorPlayer       = color.NRGBA{0xe6, 0xf0, 0xe8, 0xff}
	colorLives        = color.NRGBA{0x5f, 0xbf, 0x78, 0xff}
	colorPlayerBullet = color.NRGBA{0xff, 0xd9, 0x8a, 0xff}
	colorEnemyBullet  = color.NRGBA{0xcf, 0xe3, 0xd4, 0xff}
	colorLabel        = color.NRGBA{0x8c, 0xf2, 0xa4, 0xff}
	colorValue        = color.NRGBA{0xe6, 0xf0, 0xe8, 0xff}
	colorWarning      = color.NRGBA{0xd4, 0x56, 0x4a, 0xff}
)

type Game struct {
	player       Player
	playerBullet *PlayerBullet
	enemies      Enemies
	enemyBullets EnemyBullets
	deathAnims   []DeathAnimation
	mode         GameMode
	ufo          *Enemy
	score        int
	lives        int
	level        int
}

type Player struct {
	playerX    int
	vPlayerX   int
	vPlayerY   int
	dying      bool
	deathFrame int
}

type PlayerBullet struct {
	bulletX  int
	bulletY  int
	vBulletY int
}

type EnemyBullet struct {
	bulletX  int
	bulletY  int
	vBulletY int
}

type Enemy struct {
	enemyX    int
	enemyY    int
	vEnemyY   int
	vEnemyX   int
	enemyType int
	dead      bool
	frame     int
}

type GameMode int

type Enemies []Enemy

type EnemyBullets []EnemyBullet

type DeathAnimation struct {
	enemyX int
	enemyY int
	frame  int
}

const autostart = true

//go:embed assets/*.png
var assetFS embed.FS

func loadTinted(path string, c color.NRGBA) *ebiten.Image {
	data, err := assetFS.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	bounds := src.Bounds()
	dst := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(a >> 8)})
		}
	}
	return ebiten.NewImageFromImage(dst)
}

// drawRect fills a rectangle with one colour.
func drawRect(screen *ebiten.Image, x, y, w, h float64, c color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w, h)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	screen.DrawImage(pixelImage, op)
}

func (g *Game) keyPressed() {
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		moveRight(g)
	}
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		moveLeft(g)
	}
	if ebiten.IsKeyPressed(ebiten.KeyZ) {
		playerShoot(g)
	}
}

func moveRight(g *Game) {
	if g.player.playerX+32 >= frameWidth || g.player.dying {
		return
	}
	g.player.vPlayerX += 4
}

func moveLeft(g *Game) {
	if g.player.playerX <= 0 || g.player.dying {
		return
	}
	g.player.vPlayerX -= 4
}

func playerShoot(g *Game) {
	if g.playerBullet == nil {
		g.playerBullet = &PlayerBullet{bulletX: g.player.playerX, bulletY: playerY + 4, vBulletY: -4}
	}
}

func spawnWave(g *Game) {
	for i := range 11 {
		g.enemies = append(g.enemies, Enemy{enemyX: i * 32, enemyY: enemyY, vEnemyY: 0, vEnemyX: 0, enemyType: Squid})
	}
	for i := range 11 {
		g.enemies = append(g.enemies, Enemy{enemyX: i * 32, enemyY: enemyY + 32, vEnemyY: 0, vEnemyX: 0, enemyType: Crab})
	}
	for i := range 11 {
		g.enemies = append(g.enemies, Enemy{enemyX: i * 32, enemyY: enemyY + 64, vEnemyY: 0, vEnemyX: 0, enemyType: Crab})
	}
	for i := range 11 {
		g.enemies = append(g.enemies, Enemy{enemyX: i * 32, enemyY: enemyY + 96, vEnemyY: 0, vEnemyX: 0, enemyType: Octopus})
	}
	for i := range 11 {
		g.enemies = append(g.enemies, Enemy{enemyX: i * 32, enemyY: enemyY + 128, vEnemyY: 0, vEnemyX: 0, enemyType: Octopus})
	}
}

func (e *Enemies) update(g *Game) {
	g.enemyHit()
	if len(*e) == 0 {
		if g.level == 0 {
			spawnWave(g)
			g.level++
		} else {
			g.mode = ModeWon
			g.level++
		}
	}

	if randomNumber := rand.Float64(); randomNumber < 0.001 && g.ufo == nil {
		g.ufo = &Enemy{enemyX: 10, enemyY: 16, vEnemyX: 2, enemyType: Ufo}
	}

	// Detect if any enemy hit a boundary. Do not modify velocities
	hitRight := false
	hitLeft := false
	for i := range *e {
		if (*e)[i].enemyX > frameWidth-32 {
			hitRight = true
		}
		if (*e)[i].enemyX <= 0 {
			hitLeft = true
		}
	}

	if g.ufo != nil {
		if g.ufo.enemyX > frameWidth {
			g.ufo = nil
		} else {
			g.ufo.enemyX += g.ufo.vEnemyX
		}
	}

	// Apply direction change once per frame
	if hitRight {
		for j := range *e {
			(*e)[j].vEnemyX = -1
			(*e)[j].enemyY += 16
		}
	} else if hitLeft {
		for j := range *e {
			(*e)[j].vEnemyX = 1
			(*e)[j].enemyY += 16
		}
	}

	// update positions using velocities and possibly shoot.
	for i := range *e {
		enemy := &(*e)[i]
		enemy.enemyShoot(g)
		enemy.frame++
		if enemy.frame > 60 {
			enemy.frame = 0
		}
		enemy.enemyX += enemy.vEnemyX
		enemy.enemyY += enemy.vEnemyY
		if enemy.enemyY >= playerY {
			g.mode = ModeGameOver
		}
	}
}

func (e *Enemies) draw(screen *ebiten.Image) {
	for _, enemy := range *e {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(enemy.enemyX), float64(enemy.enemyY))
		switch enemy.enemyType {
		case Squid:
			if enemy.frame < 30 {
				screen.DrawImage(squidImage, op)
			} else {
				screen.DrawImage(squidImage2, op)
			}
		case Crab:
			if enemy.frame < 30 {
				screen.DrawImage(crabImage, op)
			} else {
				screen.DrawImage(crabImage2, op)
			}
		case Octopus:
			if enemy.frame < 30 {
				screen.DrawImage(octopusImage, op)
			} else {
				screen.DrawImage(octopusImage2, op)
			}
		}
	}
}

func (g *Game) updateDeathAnims() {
	for i := len(g.deathAnims) - 1; i >= 0; i-- {
		g.deathAnims[i].frame++
		if g.deathAnims[i].frame > 5 {
			g.deathAnims = append(g.deathAnims[:i], g.deathAnims[i+1:]...)
		}
	}
}

func (g *Game) drawDeathAnims(screen *ebiten.Image) {
	for _, anim := range g.deathAnims {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(anim.enemyX), float64(anim.enemyY))
		screen.DrawImage(deathImage, op)
	}
}

func (e *Enemy) draw(screen *ebiten.Image) {
	if e == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(e.enemyX), float64(e.enemyY))
	screen.DrawImage(ufoImage, op)
}

func (e Enemy) enemyShoot(g *Game) {
	if randomNumber := rand.Float64(); randomNumber < 0.0005+float64(g.level)*0.0002 {
		g.enemyBullets = append(g.enemyBullets, EnemyBullet{bulletX: e.enemyX, bulletY: e.enemyY + 16, vBulletY: 4})
	}
}

func (p *Player) update() {
	p.playerX += p.vPlayerX
	if p.vPlayerX != 0 {
		p.vPlayerX = 0
	}
}

func (g *Game) enemyHit() bool {
	ufoHit(g.ufo, g)
	if g.playerBullet == nil || len(g.enemies) == 0 {
		return false
	}

	for i, enemy := range g.enemies {

		// Check if bullet is within vertical range of enemy
		if enemyHitCheck(&enemy, g) {
			g.deathAnims = append(g.deathAnims, DeathAnimation{
				enemyX: enemy.enemyX,
				enemyY: enemy.enemyY,
				frame:  0,
			})
			g.enemies = append(g.enemies[:i], g.enemies[i+1:]...)
			g.playerBullet = nil
			if enemy.enemyType == Squid {
				g.score += 10
			}
			if enemy.enemyType == Crab {
				g.score += 20
			}
			if enemy.enemyType == Octopus {
				g.score += 30
			}
			return true
		}
	}
	return false
}

func ufoHit(ufo *Enemy, g *Game) bool {
	if ufo == nil || g.playerBullet == nil {
		return false
	}
	if enemyHitCheck(ufo, g) {
		g.deathAnims = append(g.deathAnims, DeathAnimation{
			enemyX: ufo.enemyX,
			enemyY: ufo.enemyY,
			frame:  0,
		})
		g.ufo = nil
		g.playerBullet = nil
		g.score += 100
		return true
	}
	return false
}

func enemyHitCheck(enemy *Enemy, g *Game) bool {
	const (
		enemySize   = 32
		enemyHeight = 32
	)
	// Check if bullet is within vertical range of enemy
	bulletInVerticalRange := g.playerBullet.bulletY == enemy.enemyY

	// Check if bullet hits enemy horizontally
	bulletHitsHorizontally := g.playerBullet.bulletX >= enemy.enemyX-enemySize/2 &&
		g.playerBullet.bulletX <= enemy.enemyX+enemySize/2

	if bulletInVerticalRange && bulletHitsHorizontally {
		return true
	}
	return false
}

func (g *Game) playerHit() bool {
	for i := len(g.enemyBullets) - 1; i >= 0; i-- {
		bullet := g.enemyBullets[i]
		// Check if bullet is within vertical range of player
		bulletInVerticalRange := bullet.bulletY == playerY

		// Check if bullet hits player horizontally
		bulletHitsHorizontally := bullet.bulletX >= g.player.playerX-16 &&
			bullet.bulletX <= g.player.playerX+16
		if bulletInVerticalRange && bulletHitsHorizontally {
			// remove the bullet that hit the player
			g.enemyBullets = append(g.enemyBullets[:i], g.enemyBullets[i+1:]...)
			return true
		}
	}
	return false
}

func (p *Player) draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(p.playerX), float64(playerY))
	if p.dying {
		// show two-frame static death images: first half then second half
		if p.deathFrame <= 20 {
			if playerDeath1 != nil {
				screen.DrawImage(playerDeath1, op)
				return
			}
		} else {
			if playerDeath2 != nil {
				screen.DrawImage(playerDeath2, op)
				return
			}
		}
	}
	// default: normal player
	screen.DrawImage(playerImage, op)
}

func (b *PlayerBullet) update(g *Game) {
	if b == nil {
		return
	}
	b.bulletY += b.vBulletY
	if b.bulletY < 0 {
		g.playerBullet = nil
	}
}

func (b *PlayerBullet) draw(screen *ebiten.Image) {
	if b == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(b.bulletX), float64(b.bulletY))
	screen.DrawImage(bulletImage, op)
}

func (b *EnemyBullets) update() {
	if b == nil {
		return
	}
	// Iterate backwards when removing elements to avoid index errors that occur if we remove items while iterating forward with a range
	for i := len(*b) - 1; i >= 0; i-- {
		(*b)[i].bulletY += (*b)[i].vBulletY
		if (*b)[i].bulletY > frameHeight {
			*b = append((*b)[:i], (*b)[i+1:]...)
		}
	}
}

func (b *EnemyBullets) draw(screen *ebiten.Image) {
	if b == nil {
		return
	}
	for _, bullet := range *b {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(bullet.bulletX), float64(bullet.bulletY))
		screen.DrawImage(enemyBulletImage, op)
	}
}

func (g *Game) scoreDisplay(screen *ebiten.Image) {
	const top = 10
	drawText(screen, "SCORE", 12, top, 2, colorLabel)
	drawText(screen, fmt.Sprintf("%05d", g.score), 12, top+18, 2, colorValue)

	level := fmt.Sprintf("%02d", g.level+1)
	drawTextCentered(screen, "LEVEL", frameWidth/2, top, 2, colorLabel)
	drawTextCentered(screen, level, frameWidth/2, top+18, 2, colorValue)

	drawTextRight(screen, "LIVES", frameWidth-12, top, 2, colorLabel)
	drawTextRight(screen, fmt.Sprint(g.lives), frameWidth-12, top+18, 2, colorValue)
}

func (g *Game) livesDisplay(screen *ebiten.Image) {
	// the ground line with the spare cannons underneath it
	drawRect(screen, 10, frameHeight-38, frameWidth-20, 2, colorLives)
	for i := 0; i < g.lives; i++ {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(16+i*32), frameHeight-30)
		screen.DrawImage(livesImage, op)
	}
}

func init() {
	pixelImage = ebiten.NewImage(1, 1)
	pixelImage.Fill(color.White)
	initFont()

	playerImage = loadTinted("assets/player.png", colorPlayer)
	livesImage = loadTinted("assets/player.png", colorLives)
	bulletImage = loadTinted("assets/bullet.png", colorPlayerBullet)
	enemyBulletImage = loadTinted("assets/bullet.png", colorEnemyBullet)
	playerDeath1 = loadTinted("assets/playerDeath1.png", colorPlayer)
	playerDeath2 = loadTinted("assets/playerDeath2.png", colorPlayer)
	squidImage = loadTinted("assets/squid.png", colorSquid)
	squidImage2 = loadTinted("assets/squid2.png", colorSquid)
	crabImage = loadTinted("assets/crab.png", colorCrab)
	crabImage2 = loadTinted("assets/crab2.png", colorCrab)
	octopusImage = loadTinted("assets/octopus.png", colorOctopus)
	octopusImage2 = loadTinted("assets/octopus2.png", colorOctopus)
	ufoImage = loadTinted("assets/ufo.png", colorUfo)
	deathImage = loadTinted("assets/death.png", colorOctopus)
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.mode == ModeStart {
		drawTextCentered(screen, "PRESS SPACE TO START", frameWidth/2, frameHeight/2, 2, colorValue)
		return
	}
	if g.mode == ModePause {
		drawTextCentered(screen, "GAME PAUSED", frameWidth/2, frameHeight/2-20, 3, colorLabel)
		drawTextCentered(screen, "PRESS P TO RESUME", frameWidth/2, frameHeight/2+30, 2, colorValue)
		return
	}
	if g.mode == ModeWon {
		drawTextCentered(screen, "YOU WON!", frameWidth/2, frameHeight/2-30, 3, colorLabel)
		drawTextCentered(screen, fmt.Sprint("ENTERING LEVEL ", g.level), frameWidth/2, frameHeight/2+16, 2, colorValue)
		drawTextCentered(screen, "PRESS SPACE TO CONTINUE", frameWidth/2, frameHeight/2+50, 2, colorValue)
		return
	}
	if g.mode == ModeGameOver {
		drawTextCentered(screen, "GAME OVER", frameWidth/2, frameHeight/2-40, 3, colorWarning)
		drawTextCentered(screen, fmt.Sprintf("SCORE %05d", g.score), frameWidth/2, frameHeight/2+8, 2, colorValue)
		drawTextCentered(screen, "PRESS R TO RESTART", frameWidth/2, frameHeight/2+44, 2, colorValue)
		return
	}
	g.player.draw(screen)
	g.playerBullet.draw(screen)
	g.enemies.draw(screen)
	g.drawDeathAnims(screen)
	g.ufo.draw(screen)
	g.enemyBullets.draw(screen)
	g.scoreDisplay(screen)
	g.livesDisplay(screen)
}

func (g *Game) Update() error {
	if g.mode == ModeGameOver {
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			*g = Game{mode: ModePlaying, lives: 3, ufo: nil}
		}
		return nil
	}
	if g.mode == ModeStart {
		if autostart || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.mode = ModePlaying
			spawnWave(g)
		}
		return nil
	}
	if g.mode == ModeWon {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.mode = ModePlaying
			g.ufo = nil
			spawnWave(g)
		}
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		if g.mode == ModePause {
			g.mode = ModePlaying
		} else {
			g.mode = ModePause
		}
	}
	if g.mode == ModePlaying {
		g.keyPressed()
		g.player.update()
		g.playerBullet.update(g)
		g.enemies.update(g)
		g.enemyBullets.update()
		g.updateDeathAnims()

		// start player death sequence if hit and not already dying
		if g.playerHit() && !g.player.dying {
			g.player.dying = true
			g.player.deathFrame = 0
		}

		// handle player death sequence
		if g.player.dying {
			g.player.deathFrame++
			// After 40 frames, finish death sequence: lose a life, reset player
			if g.player.deathFrame > 40 {
				g.player.dying = false
				g.player.deathFrame = 0
				g.lives--
				// clear enemy bullets to give player a brief reprieve
				g.enemyBullets = nil
				// reset player position to center
				g.player.playerX = frameWidth / 2
				if g.lives <= 0 {
					g.mode = ModeGameOver
				}
			}
		}
	}
	return nil
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return frameWidth, frameHeight
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Space Invaders")
	if err := ebiten.RunGame(&Game{mode: ModeStart, lives: 3, level: 0}); err != nil {
		log.Fatal(err)
	}
}

var glyphRows = map[rune][7]string{
	' ': {".....", ".....", ".....", ".....", ".....", ".....", "....."},
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'B': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'C': {".####", "#....", "#....", "#....", "#....", "#....", ".####"},
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'F': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
	'G': {".####", "#....", "#....", "#.###", "#...#", "#...#", ".####"},
	'H': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'I': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "#####"},
	'J': {"..###", "...#.", "...#.", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "#.#..", "##...", "#.#..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#", "#...#", "#...#"},
	'O': {".###.", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'P': {"####.", "#...#", "#...#", "####.", "#....", "#....", "#...."},
	'Q': {".###.", "#...#", "#...#", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "#...#", "####.", "#.#..", "#..#.", "#...#"},
	'S': {".####", "#....", "#....", ".###.", "....#", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", "#...#", ".#.#.", "..#..", ".#.#.", "#...#", "#...#"},
	'Y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#..", "..#.."},
	'Z': {"#####", "....#", "...#.", "..#..", ".#...", "#....", "#####"},
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."},
	'1': {"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'2': {".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"},
	'3': {"####.", "....#", "....#", ".###.", "....#", "....#", "####."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {".###.", "#....", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "....#", ".###."},
	'!': {"..#..", "..#..", "..#..", "..#..", "..#..", ".....", "..#.."},
	'.': {".....", ".....", ".....", ".....", ".....", ".##..", ".##.."},
	':': {".....", ".##..", ".##..", ".....", ".##..", ".##..", "....."},
	'-': {".....", ".....", ".....", "#####", ".....", ".....", "....."},
}

const (
	glyphWidth  = 5
	glyphHeight = 7
	glyphStride = 6
)

var (
	fontAtlas *ebiten.Image
	glyphSlot = map[rune]int{}
)

// initFont draws every letter once into one picture, so text is just cut-outs of it.
func initFont() {
	atlas := image.NewNRGBA(image.Rect(0, 0, len(glyphRows)*glyphStride, glyphHeight))
	slot := 0
	for r, rows := range glyphRows {
		glyphSlot[r] = slot
		for y, row := range rows {
			for x, cell := range row {
				if cell == '#' {
					atlas.SetNRGBA(slot*glyphStride+x, y, color.NRGBA{255, 255, 255, 255})
				}
			}
		}
		slot++
	}
	fontAtlas = ebiten.NewImageFromImage(atlas)
}

func textWidth(text string, scale float64) float64 {
	n := len([]rune(text))
	if n == 0 {
		return 0
	}
	return float64(n*glyphStride-1) * scale
}

func drawText(screen *ebiten.Image, text string, x, y int, scale float64, c color.Color) {
	cursor := float64(x)
	for _, r := range strings.ToUpper(text) {
		slot, ok := glyphSlot[r]
		if !ok {
			slot = glyphSlot[' ']
		}
		cut := image.Rect(slot*glyphStride, 0, slot*glyphStride+glyphWidth, glyphHeight)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cursor, float64(y))
		op.ColorScale.ScaleWithColor(c)
		screen.DrawImage(fontAtlas.SubImage(cut).(*ebiten.Image), op)
		cursor += glyphStride * scale
	}
}

func drawTextCentered(screen *ebiten.Image, text string, centerX, y int, scale float64, c color.Color) {
	drawText(screen, text, centerX-int(textWidth(text, scale)/2), y, scale, c)
}

func drawTextRight(screen *ebiten.Image, text string, rightX, y int, scale float64, c color.Color) {
	drawText(screen, text, rightX-int(textWidth(text, scale)), y, scale, c)
}