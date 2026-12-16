// Package passgen makes random passwords with crypto/rand and no modulo bias (Principle IV, research R14).
package passgen

import (
	"crypto/rand"
	"math/big"

	"github.com/herryg91/onepass/internal/pkg/apperror"
)

// The character sets; Symbols leaves out quotes, the backslash, the backtick and the space.
const (
	Upper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Lower   = "abcdefghijklmnopqrstuvwxyz"
	Digits  = "0123456789"
	Symbols = "!#$%&()*+,-./:;<=>?@[]^_{|}~"
)

type Options struct {
	Length                        int
	Upper, Lower, Digits, Symbols bool
}

// Generate returns a password with at least one character from every enabled set; the caller zeroes it.
func Generate(opt Options) ([]byte, error) {
	var sets []string
	for _, s := range []struct {
		on    bool
		chars string
	}{{opt.Upper, Upper}, {opt.Lower, Lower}, {opt.Digits, Digits}, {opt.Symbols, Symbols}} {
		if s.on {
			sets = append(sets, s.chars)
		}
	}
	if len(sets) == 0 {
		return nil, apperror.New(apperror.GeneratorNoCharset, "")
	}
	if opt.Length < 8 || opt.Length > 128 {
		return nil, apperror.New(apperror.GeneratorLengthRange, "")
	}
	all := ""
	for _, s := range sets {
		all += s
	}
	pw := make([]byte, opt.Length)
	for i := range pw {
		from := all
		if i < len(sets) {
			from = sets[i]
		}
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(from))))
		if err != nil {
			clear(pw)
			return nil, err
		}
		pw[i] = from[n.Int64()]
	}
	// Fisher–Yates, so the one-per-set characters are not always first.
	for i := len(pw) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			clear(pw)
			return nil, err
		}
		j := n.Int64()
		pw[i], pw[j] = pw[j], pw[i]
	}
	return pw, nil
}
