package apu

import (
	"sync"
)

const (
	NTSCClock = 1789773.0 // NTSC APU clock rate in Hz
	SampleRate = 44100.0
)

// APU models the Nintendo Entertainment System audio processing unit.
// It exposes the CPU register interface and generates PCM samples.
type APU struct {
	mu sync.Mutex

	pulse1  PulseChannel
	pulse2  PulseChannel
	triangle TriangleChannel
	noise   NoiseChannel

	frameCounter FrameCounter
	cycles       uint64

	sampleRate float64
	apuClock   float64
	cycleStep  float64
}

// NewAPU creates a new APU instance.
func NewAPU() *APU {
	a := &APU{
		sampleRate: SampleRate,
		apuClock:   NTSCClock,
		cycleStep:  NTSCClock / SampleRate,
	}
	a.pulse1 = NewPulseChannel(true)
	a.pulse2 = NewPulseChannel(false)
	a.triangle = NewTriangleChannel()
	a.noise = NewNoiseChannel()
	a.frameCounter = NewFrameCounter()
	return a
}

// ReadRegister handles APU status reads at $4015.
func (a *APU) ReadRegister(addr uint16) byte {
	if addr != 0x4015 {
		return 0
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	var val byte
	if a.pulse1.LengthCounter() > 0 {
		val |= 0x01
	}
	if a.pulse2.LengthCounter() > 0 {
		val |= 0x02
	}
	if a.triangle.LengthCounter() > 0 {
		val |= 0x04
	}
	if a.noise.LengthCounter() > 0 {
		val |= 0x08
	}
	return val
}

// WriteRegister handles APU register writes from $4000-$4017.
func (a *APU) WriteRegister(addr uint16, val byte) {
	a.mu.Lock()
	defer a.mu.Unlock()

	switch addr {
	case 0x4000:
		a.pulse1.WriteControl(val)
	case 0x4001:
		a.pulse1.WriteSweep(val)
	case 0x4002:
		a.pulse1.WriteTimerLow(val)
	case 0x4003:
		a.pulse1.WriteTimerHigh(val)
	case 0x4004:
		a.pulse2.WriteControl(val)
	case 0x4005:
		a.pulse2.WriteSweep(val)
	case 0x4006:
		a.pulse2.WriteTimerLow(val)
	case 0x4007:
		a.pulse2.WriteTimerHigh(val)
	case 0x4008:
		a.triangle.WriteControl(val)
	case 0x400A:
		a.triangle.WriteTimerLow(val)
	case 0x400B:
		a.triangle.WriteTimerHigh(val)
	case 0x400C:
		a.noise.WriteControl(val)
	case 0x400E:
		a.noise.WritePeriod(val)
	case 0x400F:
		a.noise.WriteLength(val)
	case 0x4015:
		a.pulse1.SetEnabled(val&0x01 != 0)
		a.pulse2.SetEnabled(val&0x02 != 0)
		a.triangle.SetEnabled(val&0x04 != 0)
		a.noise.SetEnabled(val&0x08 != 0)
	case 0x4017:
		a.frameCounter.Write(val)
	}
}

// Sample generates the next audio sample and advances internal timers.
// It is safe to call concurrently with WriteRegister.
func (a *APU) Sample() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()

	cycles := a.cycleStep
	wholeCycles := uint64(cycles)
	a.cycles += wholeCycles

	for i := uint64(0); i < wholeCycles; i++ {
		a.pulse1.TickTimer()
		a.pulse2.TickTimer()
		a.triangle.TickTimer()
		a.noise.TickTimer()
		a.frameCounter.Tick()
		if a.frameCounter.QuarterFrame() {
			a.pulse1.QuarterFrame()
			a.pulse2.QuarterFrame()
			a.triangle.QuarterFrame()
			a.noise.QuarterFrame()
		}
		if a.frameCounter.HalfFrame() {
			a.pulse1.HalfFrame()
			a.pulse2.HalfFrame()
			a.triangle.HalfFrame()
			a.noise.HalfFrame()
		}
	}

	pulseOut := a.pulse1.Output() + a.pulse2.Output()
	triangleOut := a.triangle.Output()
	noiseOut := a.noise.Output()

	return mix(pulseOut, triangleOut, noiseOut)
}

// mix combines channel outputs using the standard NES non-linear approximation.
func mix(pulse, triangle, noise float64) float64 {
	var pulseOut float64
	if pulse > 0 {
		pulseOut = 95.52 / (8128.0/pulse + 100.0)
	}
	tnd := 3.0*triangle + 2.0*noise
	var tndOut float64
	if tnd > 0 {
		tndOut = 163.67 / (24329.0/tnd + 100.0)
	}
	return pulseOut + tndOut
}
