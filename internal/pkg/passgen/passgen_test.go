package passgen_test

import (
	"bytes"
	mrand "math/rand/v2"
	"testing"

	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/passgen"
)

// T50: each set alone, 100,000 characters: chi-square below the p = 0.001 critical value for its degrees of freedom.
func TestPassgen_Unbiased(t *testing.T) {
	cases := []struct {
		name     string
		opt      passgen.Options
		set      string
		critical float64
	}{
		{"upper", passgen.Options{Upper: true}, passgen.Upper, 52.62},
		{"lower", passgen.Options{Lower: true}, passgen.Lower, 52.62},
		{"digits", passgen.Options{Digits: true}, passgen.Digits, 27.88},
		{"symbols", passgen.Options{Symbols: true}, passgen.Symbols, 55.48},
	}
	for _, c := range cases {
		c.opt.Length = 128
		counts := map[byte]int{}
		total := 0
		for total < 100_000 {
			pw, err := passgen.Generate(c.opt)
			if err != nil {
				t.Fatal(err)
			}
			for _, b := range pw {
				counts[b]++
			}
			total += len(pw)
		}
		want := float64(total) / float64(len(c.set))
		chi := 0.0
		for i := range len(c.set) {
			d := float64(counts[c.set[i]]) - want
			chi += d * d / want
		}
		if len(counts) != len(c.set) || chi > c.critical {
			t.Errorf("%s: %d distinct characters, chi-square %.2f (critical %.2f)", c.name, len(counts), chi, c.critical)
		}
	}
}

// T51: over 10,000 runs, every enabled set appears in every password.
func TestPassgen_EverySetPresent(t *testing.T) {
	sets := []string{passgen.Upper, passgen.Lower, passgen.Digits, passgen.Symbols}
	for range 10_000 {
		on := [4]bool{}
		for !on[0] && !on[1] && !on[2] && !on[3] {
			for i := range on {
				on[i] = mrand.IntN(2) == 1
			}
		}
		opt := passgen.Options{Length: 8 + mrand.IntN(121), Upper: on[0], Lower: on[1], Digits: on[2], Symbols: on[3]}
		pw, err := passgen.Generate(opt)
		if err != nil || len(pw) != opt.Length {
			t.Fatalf("%+v: %d bytes, %v", opt, len(pw), err)
		}
		for i, set := range sets {
			if on[i] != bytes.ContainsAny(pw, set) {
				t.Fatalf("%+v: set %q present=%v in %q", opt, set, !on[i], pw)
			}
		}
	}
}

func TestPassgen_Refuses(t *testing.T) {
	if _, err := passgen.Generate(passgen.Options{Length: 20}); !apperror.Is(err, apperror.GeneratorNoCharset) {
		t.Errorf("no set: %v", err)
	}
	for _, n := range []int{7, 129} {
		if _, err := passgen.Generate(passgen.Options{Length: n, Lower: true}); !apperror.Is(err, apperror.GeneratorLengthRange) {
			t.Errorf("length %d: %v", n, err)
		}
	}
}
