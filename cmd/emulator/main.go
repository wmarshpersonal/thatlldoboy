package main

import (
	"bytes"
	"flag"
	"image/color"
	"log"
	"log/slog"
	"math"
	"os"
	"sync"
	"time"

	"go.uber.org/fx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wmarshpersonal/thatlldoboy/apu"
	"github.com/wmarshpersonal/thatlldoboy/cartridge"
	"github.com/wmarshpersonal/thatlldoboy/cpu"
	"github.com/wmarshpersonal/thatlldoboy/gb"
	"github.com/wmarshpersonal/thatlldoboy/ppu"
)

const (
	SampleRate = 48000
)

type audioBuffer struct {
	m sync.Mutex
	b bytes.Buffer
}

func (b *audioBuffer) Read(p []byte) (n int, err error) {
	b.m.Lock()
	defer b.m.Unlock()

	avail := b.b.Available()
	if avail == 0 {
		return 0, nil
	} else {
		n, _ = b.b.Read(p)
		b.b.Reset()
	}

	return
}

type Game struct {
	core       gb.Core
	buffer     *ppu.PixelBuffer
	drawBuffer ppu.PixelBuffer

	frameSamples []byte
	stream       *audioBuffer
	audioContext *audio.Context
	player       *audio.Player
}

func NewGame(core gb.Core, buffer *ppu.PixelBuffer) *Game {
	return &Game{core: core, buffer: buffer, stream: &audioBuffer{}}
}

func (g *Game) Update() error {
	if g.audioContext == nil {
		g.audioContext = audio.NewContext(SampleRate)
	}

	g.core.UpdateJoyState(g.ReadJoyState())

	lastLY := g.core.LY()
	for range 17_476 {
		samples, err := g.core.RunMCycle()
		if err != nil {
			return err
		}
		g.frameSamples = append(g.frameSamples, samples[0])
		g.frameSamples = append(g.frameSamples, samples[1])
		g.frameSamples = append(g.frameSamples, samples[2])
		g.frameSamples = append(g.frameSamples, samples[3])

		if g.core.LY() != lastLY {
			lastLY = g.core.LY()
			if lastLY == 144 {
				// vblank, save screen for drawing
				copy(g.drawBuffer[:], (*g.buffer)[:])
			}
		}

	}

	if g.player == nil {
		// Pass the (infinite) stream to NewPlayer.
		// After calling Play, the stream never ends as long as the player object lives.
		var err error
		g.player, err = g.audioContext.NewPlayerF32(g.stream)
		if err != nil {
			return err
		}
		g.player.SetBufferSize(100 * time.Millisecond)
		g.player.Play()
	}

	const SamplesPerFrame = SampleRate / 60
	g.stream.m.Lock()
	for i := range SamplesPerFrame {
		p := min(len(g.frameSamples)-1, i*len(g.frameSamples)/SamplesPerFrame)
		sample := float32(g.frameSamples[p])/15 - 0.5
		bits := math.Float32bits(sample)
		g.stream.b.WriteByte(byte(bits))
		g.stream.b.WriteByte(byte(bits >> 8))
		g.stream.b.WriteByte(byte(bits >> 16))
		g.stream.b.WriteByte(byte(bits >> 24))
		g.stream.b.WriteByte(byte(bits))
		g.stream.b.WriteByte(byte(bits >> 8))
		g.stream.b.WriteByte(byte(bits >> 16))
		g.stream.b.WriteByte(byte(bits >> 24))
	}
	g.stream.m.Unlock()
	g.frameSamples = g.frameSamples[:0]

	return nil
}

func (g *Game) ReadJoyState() (s gb.JoyState) {
	if inpututil.KeyPressDuration(ebiten.KeyPeriod) > 0 {
		s |= gb.JoyStart
	}
	if inpututil.KeyPressDuration(ebiten.KeyComma) > 0 {
		s |= gb.JoySelect
	}
	if inpututil.KeyPressDuration(ebiten.KeyZ) > 0 {
		s |= gb.JoyB
	}
	if inpututil.KeyPressDuration(ebiten.KeyX) > 0 {
		s |= gb.JoyA
	}
	var (
		rightDur = inpututil.KeyPressDuration(ebiten.KeyRight)
		leftDur  = inpututil.KeyPressDuration(ebiten.KeyLeft)
		upDur    = inpututil.KeyPressDuration(ebiten.KeyUp)
		downDur  = inpututil.KeyPressDuration(ebiten.KeyDown)
	)
	switch mutExclusiveKeys(leftDur, rightDur) {
	case -1:
		s |= gb.JoyLeft
	case 1:
		s |= gb.JoyRight
	}
	switch mutExclusiveKeys(upDur, downDur) {
	case -1:
		s |= gb.JoyUp
	case 1:
		s |= gb.JoyDown
	}

	return
}

func mutExclusiveKeys(a, b int) int {
	if a != 0 && b != 0 {
		if a < b {
			return -1
		}
		return 1
	}
	if a != 0 {
		return -1
	}
	if b != 0 {
		return 1
	}
	return 0
}

func (g *Game) Draw(screen *ebiten.Image) {
	for y := range 144 {
		for x := range 160 {
			p := 255 - 63*g.drawBuffer.At(x, y)
			screen.Set(x, y, color.RGBA{p, p, p, 255})
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 160, 144
}

func main() {
	// flags
	romFile := flag.String("rom", "", "path to ROM file (required)")

	flag.Parse()

	if *romFile == "" {
		flag.Usage()
		os.Exit(1)
	}

	// run
	slog.Info("loading rom from file",
		slog.String("romFile", *romFile),
	)

	b, err := os.ReadFile(*romFile)
	if err != nil {
		panic(err)
	}
	mbc, err := cartridge.Load(b)
	if err != nil {
		panic(err)
	}

	header, err := cartridge.ReadHeader(b)
	if err != nil {
		panic(err)
	}

	slog.Info("loaded rom",
		slog.Any("header", header),
	)

	// construct gb and run
	fx.New(
		gb.Module,
		cpu.Module,
		ppu.Module,
		apu.Module,
		fx.Provide(
			NewGame,
		),
		fx.Supply(
			fx.Annotate(
				mbc,
				fx.As(new(cartridge.MBC)),
			),
		),

		fx.Invoke(func(shutdowner fx.Shutdowner, game *Game) {
			ebiten.SetWindowSize(4*160, 4*144)
			ebiten.SetWindowTitle("thatlldoboy")
			// ebiten.SetTPS(ebiten.SyncWithFPS)
			ebiten.SetScreenClearedEveryFrame(false)
			if err := ebiten.RunGame(game); err != nil {
				log.Fatal(err)
			}
			shutdowner.Shutdown()
		}),
	).Run()
}
