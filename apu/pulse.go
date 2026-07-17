package apu

// dutySequences defines the 4 pulse duty cycles (8-step sequences).
var dutySequences = [4][8]bool{
	{false, true, true, true, true, true, true, true},  // 12.5%
	{false, false, true, true, true, true, true, true}, // 25%
	{false, false, false, false, true, true, true, true}, // 50%
	{true, false, false, false, false, false, false, true}, // 25% neg
}

// lengthCounterTable maps the 5-bit length counter load value to a count.
var lengthCounterTable = [32]byte{
	0x0A, 0xFE, 0x14, 0x02, 0x28, 0x04, 0x50, 0x06,
	0xA0, 0x08, 0x03, 0x0A, 0x05, 0x0C, 0x06, 0x0E,
	0x07, 0x10, 0x09, 0x12, 0x0B, 0x14, 0x0D, 0x16,
	0x0F, 0x18, 0x12, 0x1A, 0x15, 0x1C, 0x1B, 0x1E,
}

// PulseChannel models one of the two NES pulse wave channels.
type PulseChannel struct {
	enabled bool
	isPulse1 bool

	duty       byte
	constant   bool
	volume     byte
	envelope   Envelope

	sweepEnabled bool
	sweepNegate  bool
	sweepShift   byte
	sweepPeriod  byte
	sweepReload  bool
	sweepDivider byte
	sweepMute    bool

	timer      uint16
	timerValue uint16
	sequencePos byte

	lengthCounter byte
}

// NewPulseChannel creates a new pulse channel.
func NewPulseChannel(isPulse1 bool) PulseChannel {
	return PulseChannel{isPulse1: isPulse1}
}

func (p *PulseChannel) WriteControl(val byte) {
	p.duty = (val >> 6) & 0x03
	p.constant = val&0x10 != 0
	p.volume = val & 0x0F
	p.envelope.loop = val&0x20 != 0
	p.envelope.period = val & 0x0F
	p.envelope.start = true
}

func (p *PulseChannel) WriteSweep(val byte) {
	p.sweepEnabled = val&0x80 != 0
	p.sweepPeriod = ((val >> 4) & 0x07) + 1
	p.sweepNegate = val&0x08 != 0
	p.sweepShift = val & 0x07
	p.sweepReload = true
}

func (p *PulseChannel) WriteTimerLow(val byte) {
	p.timer = (p.timer & 0xFF00) | uint16(val)
}

func (p *PulseChannel) WriteTimerHigh(val byte) {
	p.timer = (p.timer & 0x00FF) | (uint16(val&0x07) << 8)
	p.timerValue = p.timer
	p.sequencePos = 0
	p.lengthCounter = lengthCounterTable[(val>>3)&0x1F]
	p.envelope.start = true
}

func (p *PulseChannel) SetEnabled(enabled bool) {
	p.enabled = enabled
	if !enabled {
		p.lengthCounter = 0
	}
}

func (p *PulseChannel) LengthCounter() byte {
	return p.lengthCounter
}

func (p *PulseChannel) TickTimer() {
	if p.timerValue == 0 {
		p.timerValue = p.timer
		p.sequencePos = (p.sequencePos + 1) % 8
	} else {
		p.timerValue--
	}
}

func (p *PulseChannel) QuarterFrame() {
	p.envelope.Tick()
}

func (p *PulseChannel) HalfFrame() {
	p.lengthTick()
	p.sweepTick()
}

func (p *PulseChannel) lengthTick() {
	if p.lengthCounter > 0 && !p.envelope.loop {
		p.lengthCounter--
	}
}

func (p *PulseChannel) sweepTick() {
	if p.sweepReload {
		p.sweepDivider = p.sweepPeriod
		p.sweepReload = false
	} else if p.sweepDivider > 0 {
		p.sweepDivider--
	} else {
		p.sweepDivider = p.sweepPeriod
		if p.sweepEnabled && p.sweepShift > 0 {
			p.updateSweepTarget()
		}
	}
}

func (p *PulseChannel) updateSweepTarget() {
	change := p.timer >> p.sweepShift
	if p.sweepNegate {
		if p.isPulse1 {
			p.timer -= change - 1
		} else {
			p.timer -= change
		}
	} else {
		p.timer += change
	}
	if p.timer < 8 || p.timer > 0x7FF {
		p.sweepMute = true
	} else {
		p.sweepMute = false
	}
}

func (p *PulseChannel) Output() float64 {
	if !p.enabled || p.lengthCounter == 0 || p.sweepMute {
		return 0
	}
	if !dutySequences[p.duty][p.sequencePos] {
		return 0
	}
	if p.constant {
		return float64(p.volume) / 15.0
	}
	return float64(p.envelope.Value()) / 15.0
}

// Envelope models the NES volume envelope generator.
type Envelope struct {
	start    bool
	loop     bool
	period   byte
	divider  byte
	decay    byte
}

func (e *Envelope) Tick() {
	if e.start {
		e.start = false
		e.decay = 15
		e.divider = e.period
		return
	}
	if e.divider == 0 {
		e.divider = e.period
		if e.decay > 0 {
			e.decay--
		} else if e.loop {
			e.decay = 15
		}
	} else {
		e.divider--
	}
}

func (e *Envelope) Value() byte {
	return e.decay
}
