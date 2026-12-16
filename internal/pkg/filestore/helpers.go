package filestore

import "github.com/herryg91/sandi/internal/pkg/apperror"

// failed passes an apperror on and turns any other error into code; nil stays nil.
func failed(err error, code apperror.Code) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*apperror.Error); ok {
		return e
	}
	return apperror.New(code, "")
}
