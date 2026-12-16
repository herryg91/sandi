package netguard_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/herryg91/onepass/internal/pkg/netguard"
)

// T41: after Install, http.Get fails without opening a socket.
func TestNetguard_BlocksHTTP(t *testing.T) {
	netguard.Install()
	for _, get := range []func(string) (*http.Response, error){http.Get, http.DefaultClient.Get, (&http.Client{}).Get} {
		resp, err := get("http://127.0.0.1:1/")
		if resp != nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(err, netguard.ErrDisabled) {
			t.Errorf("got %v, want %v", err, netguard.ErrDisabled)
		}
	}
}
