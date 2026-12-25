// Package level lays out the rooms of a new game. It knows nothing of the engine.
package level

import (
	"errors"
	"math/rand/v2"
	"strings"
)

// Seed names a map. Its 60 bits are twelve digits of Crockford's Base32, which
// leaves out letters that look like others.
type Seed uint64

const (
	digits     = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	seedLength = 12
)

var (
	ErrSeedEmpty  = errors.New("the seed is empty")
	ErrSeedLong   = errors.New("the seed is longer than 12 characters")
	ErrSeedLetter = errors.New("the seed has a character that is not allowed")
)

// ParseSeed reads what a player typed. Spaces, hyphens and lower case are fine.
func ParseSeed(text string) (Seed, error) {
	text = strings.NewReplacer(" ", "", "-", "", "O", "0", "I", "1", "L", "1").Replace(strings.ToUpper(text))
	if text == "" {
		return 0, ErrSeedEmpty
	}
	s := Seed(0)
	for _, c := range text {
		n := strings.IndexRune(digits, c)
		if n < 0 {
			return 0, ErrSeedLetter
		}
		s = s<<5 | Seed(n)
	}
	if len(text) > seedLength {
		return 0, ErrSeedLong
	}
	return s, nil
}

func (s Seed) String() string {
	var b strings.Builder
	for i := seedLength - 1; i >= 0; i-- {
		b.WriteByte(digits[s>>(5*i)&31])
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
	}
	return b.String()
}

// RandomSeed gives a seed for a new game.
func RandomSeed() Seed { return Seed(rand.Uint64() >> 4) }
