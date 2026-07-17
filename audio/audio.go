package audio

import (
	"fc-emulator/apu"
	"github.com/ebitengine/oto/v3"
	"io"
)

const (
	channels   = 1
	bitDepth   = 2 // 16-bit
	bufferSize = 1024
)

// apuReader wraps an APU and produces PCM samples through the io.Reader interface.
type apuReader struct {
	apu *apu.APU
	buf []byte
}

func newAPUReader(apu *apu.APU) *apuReader {
	return &apuReader{
		apu: apu,
		buf: make([]byte, 0, bufferSize*channels*bitDepth),
	}
}

func (r *apuReader) Read(p []byte) (int, error) {
	for len(r.buf) < len(p) {
		sample := r.apu.Sample()
		if sample > 1.0 {
			sample = 1.0
		}
		if sample < -1.0 {
			sample = -1.0
		}
		s := int16(sample * 32767)
		r.buf = append(r.buf, byte(s), byte(s>>8))
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}

// Player wraps an oto audio player and feeds it samples from an APU.
type Player struct {
	player *oto.Player
}

// NewPlayer creates an audio player that plays samples from the given APU.
func NewPlayer(a *apu.APU) (*Player, error) {
	op := &oto.NewContextOptions{
		SampleRate:   int(apu.SampleRate),
		ChannelCount: channels,
		Format:       oto.FormatSignedInt16LE,
	}

	ctx, ready, err := oto.NewContext(op)
	if err != nil {
		return nil, err
	}
	<-ready

	player := ctx.NewPlayer(newAPUReader(a))
	return &Player{player: player}, nil
}

// Start begins streaming audio.
func (p *Player) Start() {
	p.player.Play()
}

// Stop stops the audio player.
func (p *Player) Stop() error {
	return p.player.Close()
}

var _ io.Reader = (*apuReader)(nil)
