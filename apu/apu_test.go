package apu

import (
	"testing"
)

func TestAPUWriteAndReadStatus(t *testing.T) {
	a := NewAPU()

	// Enable pulse 1 and triangle via $4015.
	a.WriteRegister(0x4015, 0x05)

	// Load length counters.
	a.WriteRegister(0x4000, 0x30) // constant volume, full volume
	a.WriteRegister(0x4003, 0xF0) // length counter load = table[0x1E] = 0x1E

	a.WriteRegister(0x4008, 0x80) // linear control
	a.WriteRegister(0x400B, 0xF0) // length counter load

	status := a.ReadRegister(0x4015)
	if status&0x01 == 0 {
		t.Errorf("expected pulse 1 length counter active")
	}
	if status&0x04 == 0 {
		t.Errorf("expected triangle length counter active")
	}
}

func TestPulseOutput(t *testing.T) {
	p := NewPulseChannel(true)
	p.SetEnabled(true)
	p.WriteControl(0x30) // constant volume, volume 0
	p.WriteTimerLow(0x50)
	p.WriteTimerHigh(0xF0)

	if p.LengthCounter() == 0 {
		t.Errorf("expected non-zero length counter")
	}

	out := p.Output()
	if out < 0 || out > 1 {
		t.Errorf("pulse output out of range: %v", out)
	}
}

func TestTriangleOutput(t *testing.T) {
	tr := NewTriangleChannel()
	tr.SetEnabled(true)
	tr.WriteControl(0x80)
	tr.WriteTimerLow(0x50)
	tr.WriteTimerHigh(0xF0)

	if tr.LengthCounter() == 0 {
		t.Errorf("expected non-zero length counter")
	}

	out := tr.Output()
	if out < 0 || out > 1 {
		t.Errorf("triangle output out of range: %v", out)
	}
}

func TestNoiseOutput(t *testing.T) {
	n := NewNoiseChannel()
	n.SetEnabled(true)
	n.WriteControl(0x30)
	n.WritePeriod(0x00)
	n.WriteLength(0xF0)

	if n.LengthCounter() == 0 {
		t.Errorf("expected non-zero length counter")
	}

	out := n.Output()
	if out < 0 || out > 1 {
		t.Errorf("noise output out of range: %v", out)
	}
}

func TestMixerNoDivideByZero(t *testing.T) {
	out := mix(0, 0, 0)
	if out != 0 {
		t.Errorf("expected silence, got %v", out)
	}
}
