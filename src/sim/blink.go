package sim

import "math"

const (
	blinkBase  = 455 // normal difficulty: 455 to 665
	blinkSpan  = 210
	blinkDrain = 0.6
	blinkEnd   = -20 // eyes fully open again
	blinkHold  = -10 // middle of the closed phase
)

// Blink counts down to 0 with open eyes and on to -20 while they are closed.
type Blink struct {
	Timer, Freq float64
	Rand        func() float64 // 0 to 1

	soothed, drain float64 // ticks left and how fast the eyes tire meanwhile
}

func NewBlink(rand func() float64) *Blink {
	b := &Blink{Rand: rand}
	b.reset()
	return b
}

func (b *Blink) reset() {
	b.Freq = blinkBase + blinkSpan*b.Rand()
	b.Timer = b.Freq
}

// Update advances the timer. pressed starts a blink, held keeps eyes closed.
func (b *Blink) Update(ticks float64, pressed, held bool) {
	if pressed && b.Timer > 0 {
		b.Timer = 0
	}
	if b.soothed > 0 {
		b.soothed -= ticks
	} else {
		b.drain = 1
	}
	if b.Timer > 0 {
		b.Timer -= ticks * blinkDrain * b.drain
	} else {
		b.Timer -= ticks
	}
	if held && b.Timer < blinkHold {
		b.Timer = blinkHold
	}
	if b.Timer <= blinkEnd {
		b.reset()
	}
}

// Soothe rests the eyes. For some ticks they tire slower, drain is the part of
// the usual speed.
func (b *Blink) Soothe(drain, ticks float64) {
	b.Timer, b.drain, b.soothed = b.Freq, drain, ticks
}

// Darkness is 0 with open eyes and 1 with closed eyes.
func (b *Blink) Darkness() float64 {
	switch {
	case b.Timer >= 0:
		return 0
	case b.Timer > -5 || b.Timer <= -15:
		return math.Abs(sinDeg(b.Timer * 18))
	}
	return 1
}

// Fraction is the remaining time with open eyes, for the meter.
func (b *Blink) Fraction() float64 { return min(max(b.Timer/b.Freq, 0), 1) }
