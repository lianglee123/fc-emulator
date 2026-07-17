package apu

// noisePeriodTable maps the noise timer index to an APU timer period.
var noisePeriodTable = [16]uint16{
	4, 8, 16, 32, 64, 96, 128, 160,
	202, 254, 380, 508, 762, 1016, 2034, 4068,
}

// NoiseChannel models the NES noise channel.
type NoiseChannel struct {
	enabled bool

	constant    bool
	volume      byte
	envelope    Envelope

	mode       bool
	timer      uint16
	timerValue uint16
	shift      uint16

	lengthCounter byte
}

// NewNoiseChannel creates a new noise channel.
func NewNoiseChannel() NoiseChannel {
	return NoiseChannel{shift: 1}
}

func (n *NoiseChannel) WriteControl(val byte) {
	n.constant = val&0x10 != 0
	n.volume = val & 0x0F
	n.envelope.loop = val&0x20 != 0
	n.envelope.period = val & 0x0F
	n.envelope.start = true
}

func (n *NoiseChannel) WritePeriod(val byte) {
	n.mode = val&0x80 != 0
	n.timer = noisePeriodTable[val&0x0F]
}

func (n *NoiseChannel) WriteLength(val byte) {
	n.lengthCounter = lengthCounterTable[(val>>3)&0x1F]
	n.envelope.start = true
}

func (n *NoiseChannel) SetEnabled(enabled bool) {
	n.enabled = enabled
	if !enabled {
		n.lengthCounter = 0
	}
}

func (n *NoiseChannel) LengthCounter() byte {
	return n.lengthCounter
}

func (n *NoiseChannel) TickTimer() {
	if n.timerValue == 0 {
		n.timerValue = n.timer
		n.clockShift()
	} else {
		n.timerValue--
	}
}

func (n *NoiseChannel) clockShift() {
	var feedback uint16
	if n.mode {
		feedback = (n.shift & 0x01) ^ ((n.shift >> 6) & 0x01)
	} else {
		feedback = (n.shift & 0x01) ^ ((n.shift >> 1) & 0x01)
	}
	n.shift = (n.shift >> 1) | (feedback << 14)
}

func (n *NoiseChannel) QuarterFrame() {
	n.envelope.Tick()
}

func (n *NoiseChannel) HalfFrame() {
	if n.lengthCounter > 0 && !n.envelope.loop {
		n.lengthCounter--
	}
}

func (n *NoiseChannel) Output() float64 {
	if !n.enabled || n.lengthCounter == 0 || n.shift&0x01 != 0 {
		return 0
	}
	if n.constant {
		return float64(n.volume) / 15.0
	}
	return float64(n.envelope.Value()) / 15.0
}
