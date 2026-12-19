//go:build android

package saf

import (
	"os"

	"github.com/herryg91/sandi/internal/pkg/androidx"
)

func OpenBackupSource(loc string) (*os.File, error) {
	place, ok := Parse(loc)
	if !ok || place.Authority != LocalAuthority || place.Doc == "" {
		return nil, ErrNotLocal
	}
	return androidx.OpenContentFile(loc, "r")
}
