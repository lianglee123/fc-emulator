package apu

// FrameCounter generates the quarter-frame and half-frame clocks for the APU.
type FrameCounter struct {
	mode5Step bool
	irqInhibit bool
	counter   uint16
}

// NewFrameCounter creates a new frame counter.
func NewFrameCounter() FrameCounter {
	return FrameCounter{}
}

func (f *FrameCounter) Write(val byte) {
	f.mode5Step = val&0x80 != 0
	f.irqInhibit = val&0x40 != 0
	f.counter = 0
}

func (f *FrameCounter) Tick() {
	f.counter++
}

// QuarterFrame returns true when a quarter frame clock should fire.
func (f *FrameCounter) QuarterFrame() bool {
	if f.mode5Step {
		return f.counter == 3728 || f.counter == 7456 || f.counter == 11185 || f.counter == 18640
	}
	return f.counter == 3728 || f.counter == 7456 || f.counter == 11185 || f.counter == 14914
}

// HalfFrame returns true when a half frame clock should fire.
func (f *FrameCounter) HalfFrame() bool {
	if f.mode5Step {
		return f.counter == 7456 || f.counter == 18640
	}
	return f.counter == 7456 || f.counter == 14914
}
