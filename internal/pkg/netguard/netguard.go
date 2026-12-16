// Package netguard makes every HTTP call in the process fail (Principle I, research R3).
package netguard

import (
	"errors"
	"net/http"
)

// ErrDisabled is returned by every HTTP request once Install has run.
var ErrDisabled = errors.New("network disabled")

type refuse struct{}

func (refuse) RoundTrip(*http.Request) (*http.Response, error) { return nil, ErrDisabled }

// Install replaces the default HTTP transport and client, which Fyne's URL loading uses.
func Install() {
	http.DefaultTransport = refuse{}
	http.DefaultClient.Transport = refuse{}
}
