package strength_test

import (
	"bufio"
	"bytes"
	_ "embed"
	"strings"
	"testing"

	"github.com/herryg91/onepass/internal/pkg/strength"
)

//go:embed common.txt
var common []byte

// T52: weak master passwords are rejected, each with a reason.
func TestStrength_RejectsWeak(t *testing.T) {
	var weak []string
	sc := bufio.NewScanner(bytes.NewReader(common))
	for sc.Scan() && len(weak) < 1000 {
		weak = append(weak, sc.Text(), strings.ToUpper(sc.Text())+"2024!")
	}
	weak = append(weak,
		"short", "abc123", "Tr0ub4dor&3",
		"aaaaaaaaaaaaaaaa", "aaaaaaaaaaaaaaab", "1234567890123456", "abcdefghijklmnop",
		"qwertyuiopasdfgh", "qwertyqwertyqwerty", "zxcvbnmzxcvbnm12", "9876543210987654",
		"passwordpassword", "iloveyou12345678", "password123456789!",
	)
	for _, pw := range weak {
		r := strength.Estimate([]byte(pw))
		if r.Level != strength.Weak || r.Reason == "" {
			t.Errorf("%q: level %v, reason %q; want Weak with a reason", pw, r.Level, r.Reason)
		}
	}
}

func TestStrength_Levels(t *testing.T) {
	cases := []struct {
		pw   string
		want strength.Level
	}{
		{"mulecabinorb", strength.Fair},
		{"mule-cabin-orbit", strength.Good},
		{"Mule-Cabin-Orbit-7", strength.Strong},
		{"test-only-not-a-real-password", strength.Strong},
		{"vR7#qL2!xN9@wK4$zT6^", strength.Strong},
	}
	for _, c := range cases {
		if r := strength.Estimate([]byte(c.pw)); r.Level != c.want {
			t.Errorf("%q: %v (%q), want %v", c.pw, r.Level, r.Reason, c.want)
		}
	}
}
