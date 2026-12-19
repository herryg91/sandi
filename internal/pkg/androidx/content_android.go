//go:build android

package androidx

import (
	"os"
)

func OpenContentFile(location, mode string) (*os.File, error) {
	fd := int32(-1)
	err := Run(func(j *J) error {
		cr := j.Call(j.App(), "getContentResolver", "()Landroid/content/ContentResolver;")
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(location)))
		pfd := j.Call(cr, "openFileDescriptor", "(Landroid/net/Uri;Ljava/lang/String;)Landroid/os/ParcelFileDescriptor;",
			u, j.Str([]byte(mode)))
		if j.Err() != nil {
			return j.Err()
		}
		if pfd == 0 {
			return os.ErrNotExist
		}
		fd = j.Int(pfd, "detachFd", "()I")
		return nil
	})
	if err != nil {
		return nil, err
	}
	if fd < 0 {
		return nil, os.ErrInvalid
	}
	return os.NewFile(uintptr(fd), "backup document"), nil
}
