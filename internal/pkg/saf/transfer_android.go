//go:build android

package saf

import (
	"os"

	"github.com/herryg91/sandi/internal/pkg/androidx"
)

// OpenPicked opens a picked document for reading and returns the name its provider shows for it.
func OpenPicked(loc string) (string, *os.File, error) {
	if _, ok := ParseDocument(loc); !ok {
		return "", nil, ErrNotLocal
	}
	var name string
	if err := androidx.Run(func(j *androidx.J) error {
		name, _ = stat(j, j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(loc))))
		return nil
	}); err != nil {
		return "", nil, mapErr(err)
	}
	f, err := androidx.OpenContentFile(loc, "r")
	return name, f, mapErr(err)
}

// CreateExact makes a new empty document called name in a picked folder. exact is false when the
// provider gave it another name, as it does when name is taken; the document is there all the same.
func CreateExact(folder, name string) (d Doc, exact bool, err error) {
	want, err := Child(folder, name)
	if err != nil {
		return Doc{}, false, err
	}
	d, err = createEmpty(Parent(want), name)
	return d, err == nil && d.Name == name && SameDocument(d.Loc, want), err
}

// OpenDocument opens a document in a picked folder; mode is "r" or "w".
func OpenDocument(loc, mode string) (*os.File, error) {
	if p, ok := Parse(loc); !ok || p.Authority != LocalAuthority || p.Doc == "" {
		return nil, ErrNotLocal
	}
	f, err := androidx.OpenContentFile(loc, mode)
	return f, mapErr(err)
}
