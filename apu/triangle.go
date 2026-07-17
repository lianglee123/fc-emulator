package apu

// triangleSequence is the 32-step triangle waveform.
var triangleSequence = [32]byte{
	15, 14, 13, 12, 11, 10, 9, 8,
	7, 6, 5, 4, 3, 2, 1, 0,
	0, 1, 2, 3, 4, 5, 6, 7,
	8, 9, 10, 11, 12, 13, 14, 15,
}

// TriangleChannel models the NES triangle wave channel.
type TriangleChannel struct {
	enabled bool

	linearReload    bool
	linearPeriod    byte
	linearCounter   byte
	linearControl   bool

	timer      uint16
	timerValue uint16
	sequencePos byte

	lengthCounter byte
}

// NewTriangleChannel creates a new triangle channel.
func NewTriangleChannel() TriangleChannel {
	return TriangleChannel{}
}

func (t *TriangleChannel) WriteControl(val byte) {
	t.linearControl = val&0x80 != 0
	t.linearPeriod = val & 0x7F
	t.linearReload = true
}

func (t *TriangleChannel) WriteTimerLow(val byte) {
	t.timer = (t.timer & 0xFF00) | uint16(val)
}

func (t *TriangleChannel) WriteTimerHigh(val byte) {
	t.timer = (t.timer & 0x00FF) | (uint16(val&0x07) << 8)
	t.timerValue = t.timer
	t.lengthCounter = lengthCounterTable[(val>>3)&0x1F]
	t.linearReload = true
}

func (t *TriangleChannel) SetEnabled(enabled bool) {
	t.enabled = enabled
	if !enabled {
		t.lengthCounter = 0
	}
}

func (t *TriangleChannel) LengthCounter() byte {
	return t.lengthCounter
}

func (t *TriangleChannel) TickTimer() {
	if t.timerValue == 0 {
		t.timerValue = t.timer
		if t.lengthCounter > 0 && t.linearCounter > 0 {
			t.sequencePos = (t.sequencePos + 1) % 32
		}
	} else {
		t.timerValue--
	}
}

func (t *TriangleChannel) QuarterFrame() {
	if t.linearReload {
		t.linearCounter = t.linearPeriod
	} else if t.linearCounter > 0 {
		t.linearCounter--
	}
	if !t.linearControl {
		t.linearReload = false
	}
}

func (t *TriangleChannel) HalfFrame() {
	if t.lengthCounter > 0 && !t.linearControl {
		t.lengthCounter--
	}
}

func (t *TriangleChannel) Output() float64 {
	if !t.enabled || t.lengthCounter == 0 || t.linearCounter == 0 {
		return 0
	}
	return float64(triangleSequence[t.sequencePos]) / 15.0
}
