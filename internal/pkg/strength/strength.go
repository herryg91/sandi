// Package strength rates a master password and says why a weak one is weak (research R13).
package strength

import (
	"bufio"
	"bytes"
	_ "embed"
	"math"
	"unicode"
	"unicode/utf8"
)

type Level int

const (
	Weak Level = iota
	Fair
	Good
	Strong
)

// Result is the meter's level and, for Weak, the reason shown to the user.
type Result struct {
	Level  Level
	Reason string
}

const minLength = 12

//go:embed common.txt
var commonList []byte

// The 10,000 most common passwords of the zxcvbn list, lowercased (NOTICE).
var common = map[string]struct{}{}

var keyboardRows = []string{"qwertyuiop", "asdfghjkl", "zxcvbnm", "1234567890", "abcdefghijklmnopqrstuvwxyz"}

func init() {
	sc := bufio.NewScanner(bytes.NewReader(commonList))
	for sc.Scan() {
		common[sc.Text()] = struct{}{}
	}
}

// Estimate never keeps pw; the lowercased copy it makes is zeroed before it returns.
func Estimate(pw []byte) Result {
	runes := utf8.RuneCount(pw)
	if runes < minLength {
		return Result{Weak, "Use at least 12 characters"}
	}
	lower := bytes.ToLower(pw)
	defer clear(lower)

	// A common password, as is, with trailing digits and symbols, or as the larger part of a longer one.
	end := len(lower)
	for end > 0 && !unicode.IsLetter(rune(lower[end-1])) {
		end--
	}
	if _, ok := common[string(lower[:end])]; ok && end > 0 {
		return Result{Weak, "This is a commonly used password"}
	}
	for i := len(lower); i >= 6 && 2*i >= len(lower); i-- {
		if _, ok := common[string(lower[:i])]; ok {
			return Result{Weak, "This is a commonly used password"}
		}
	}

	// Repeats and sequences: mostly one character, or mostly runs of 4+ along a keyboard row or the alphabet.
	counts := map[byte]int{}
	most := 0
	for _, c := range lower {
		counts[c]++
		most = max(most, counts[c])
	}
	covered := make([]bool, len(lower))
	for i := 0; i < len(lower); {
		run := 1
		for _, row := range keyboardRows {
			for _, dir := range []int{1, -1} {
				at := bytes.IndexByte([]byte(row), lower[i])
				n := 1
				for at >= 0 && i+n < len(lower) && at+dir*n >= 0 && at+dir*n < len(row) && row[at+dir*n] == lower[i+n] {
					n++
				}
				run = max(run, n)
			}
		}
		for n := 1; i+n < len(lower) && lower[i+n] == lower[i]; n++ {
			run = max(run, n+1)
		}
		if run >= 4 {
			for k := i; k < i+run; k++ {
				covered[k] = true
			}
			i += run
			continue
		}
		i++
	}
	n := 0
	for _, c := range covered {
		if c {
			n++
		}
	}
	if 2*most >= len(lower) || 10*n >= 6*len(lower) {
		return Result{Weak, "Avoid repeats and sequences like aaaa or 1234"}
	}

	// Entropy: length × log2(pool), less a penalty for repeated characters.
	pool := 0
	var hasLower, hasUpper, hasDigit, hasSymbol, hasOther bool
	for _, r := range string(pw) {
		switch {
		case r >= 'a' && r <= 'z':
			hasLower = true
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= '0' && r <= '9':
			hasDigit = true
		case r < 128:
			hasSymbol = true
		default:
			hasOther = true
		}
	}
	for _, set := range []struct {
		on   bool
		size int
	}{{hasLower, 26}, {hasUpper, 26}, {hasDigit, 10}, {hasSymbol, 33}, {hasOther, 100}} {
		if set.on {
			pool += set.size
		}
	}
	bits := float64(runes) * math.Log2(float64(pool)) * (0.5 + 0.5*float64(len(counts))/float64(len(lower)))
	switch {
	case bits >= 90:
		return Result{Level: Strong}
	case bits >= 60:
		return Result{Level: Good}
	}
	return Result{Level: Fair}
}
