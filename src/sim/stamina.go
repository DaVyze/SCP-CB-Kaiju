package sim

const (
	staminaMax       = 100
	staminaExhausted = -20
)

type Stamina struct{ Value float64 }

func NewStamina() *Stamina { return &Stamina{staminaMax} }

// Update recovers and drains stamina and reports whether the player sprints.
func (s *Stamina) Update(ticks float64, moving, sprintHeld, crouched bool) bool {
	rate := 0.15 * 1.25
	if moving {
		rate = 0.15 / 1.25
	}
	s.Value = min(s.Value+rate*ticks, staminaMax)
	if !moving || !sprintHeld || crouched || s.Value <= 0 {
		return false
	}
	s.Value -= 0.4 * ticks
	if s.Value <= 0 {
		s.Value = staminaExhausted
	}
	return true
}
