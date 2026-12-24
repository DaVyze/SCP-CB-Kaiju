// Package sim holds the player rules of the original game without any engine
// code. All rates are per tick, and the original runs at 70 ticks per second.
package sim

import "math"

const TicksPerSecond = 70

// Ticks converts a frame time. Long frames are cut to 5 ticks like FPSfactor.
func Ticks(dt float64) float64 { return min(max(dt*TicksPerSecond, 0), 5) }

// Curve moves old towards target and never past it (CurveValue).
func Curve(target, old, smooth, ticks float64) float64 {
	return old + (target-old)*min(ticks/smooth, 1)
}

func sinDeg(a float64) float64 { return math.Sin(a * math.Pi / 180) }
