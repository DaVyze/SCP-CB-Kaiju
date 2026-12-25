package sim

const (
	fanInertia = 150 // ticks, how slowly it gains and loses speed
)

// Fan is a motor that switches itself on and off, like the event "room2fan" of
// the original.
type Fan struct {
	On    bool
	Speed float64 // 0 stands still, 1 is full speed
	Turns float64 // seconds at full speed that would have turned it this far

	left float64 // seconds until the next switch
}

// Update moves the fan on. next is asked for the pause until the following
// switch and whether the fan runs until then.
func (f *Fan) Update(seconds float64, next func() (wait float64, on bool)) {
	if f.left -= seconds; f.left <= 0 {
		first := f.left == -seconds
		wait, on := next()
		f.left = wait
		if !first { // keep the state it starts with for one round
			f.On = on
		}
	}
	target := 0.0
	if f.On {
		target = 1
	}
	f.Speed = Curve(target, f.Speed, fanInertia, seconds*TicksPerSecond)
	f.Turns += f.Speed * seconds
}
