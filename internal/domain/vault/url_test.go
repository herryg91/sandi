package vault_test

import (
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestNormalizeURL(t *testing.T) {
	limit := "https://example.com/" + strings.Repeat("a", 2048-len("https://example.com/"))
	for _, c := range []struct {
		in, form, upgrade string
	}{
		{"   ", "", ""},
		{" https://bank.example.com ", "https://bank.example.com", "https://bank.example.com"},
		{"http://localhost", "http://localhost", "http://localhost"},
		{"HTTPS://shop.example.com", "HTTPS://shop.example.com", "HTTPS://shop.example.com"},
		{"hTtP://[2001:db8::1]:8080", "hTtP://[2001:db8::1]:8080", "hTtP://[2001:db8::1]:8080"},
		{"shop.example.com/login", "", "https://shop.example.com/login"},
		{"192.0.2.1:8080", "", "https://192.0.2.1:8080"},
		{"localhost:3000", "", "https://localhost:3000"},
		{"com.example.app", "", "https://com.example.app"},
		{"[2001:db8::1]:8080", "", "https://[2001:db8::1]:8080"},
		{"example.com/a@b", "", "https://example.com/a@b"},
		{"shop.example.com/login?next=https://example.com", "", "https://shop.example.com/login?next=https://example.com"},
		{"shop.example.com?q=1", "", "https://shop.example.com?q=1"},
		{"https://example.com/100%", "https://example.com/100%", "https://example.com/100%"},
		{"https://sam@example.com/a", "https://sam@example.com/a", "https://sam@example.com/a"},
		{"https://sam@", "", ""},
		{"https://example.com:port", "", ""},
		{"Online shop app", "", ""},
		{"my.app://open", "", ""},
		{"ftp://shop.example.com", "", ""},
		{"me@example.com", "", ""},
		{"https://", "", ""},
		{"https:///example.com", "", ""},
		{"https://example.com/white space", "", ""},
		{"https://example.com/a\nb", "", ""},
		{"https://example.com/\x7f", "", ""},
		{limit, limit, limit},
		{limit + "a", "", ""},
		{strings.TrimPrefix(limit, "https://") + "a", "", ""},
	} {
		for _, upgrade := range []bool{false, true} {
			want := c.form
			if upgrade {
				want = c.upgrade
			}
			got, err := vault.NormalizeURL(c.in, upgrade)
			if strings.TrimSpace(c.in) != "" && want == "" {
				if !apperror.Is(err, apperror.ItemURLInvalid) || got != "" {
					t.Errorf("upgrade %v, invalid input %q: %q %v", upgrade, c.in, got, err)
				}
			} else if err != nil || got != want {
				t.Errorf("upgrade %v, input %q: got %q, want %q (%v)", upgrade, c.in, got, want, err)
			}
		}
	}
}
