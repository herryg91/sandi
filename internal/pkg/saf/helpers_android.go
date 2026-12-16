//go:build android

package saf

import (
	"errors"
	"strings"

	"github.com/herryg91/sandi/internal/pkg/androidx"
)

// stat reads a document's display name and flags.
func stat(j *androidx.J, u androidx.Ref) (string, int32) {
	cr := j.Call(j.App(), "getContentResolver", resolver)
	cur := j.Call(cr, "query",
		"(Landroid/net/Uri;[Ljava/lang/String;Ljava/lang/String;[Ljava/lang/String;Ljava/lang/String;)Landroid/database/Cursor;",
		u, j.StrArray("_display_name", "flags"), nil, nil, nil)
	if cur == 0 {
		return "", 0
	}
	defer j.Void(cur, "close", "()V")
	if !j.Bool(cur, "moveToFirst", "()Z") {
		return "", 0
	}
	return j.GoStr(j.Call(cur, "getString", "(I)Ljava/lang/String;", int32(0))), j.Int(cur, "getInt", "(I)I", int32(1))
}

// mapErr marks a Java SecurityException as ErrPermission.
func mapErr(err error) error {
	if err != nil && strings.Contains(err.Error(), "SecurityException") {
		return errors.Join(ErrPermission, err)
	}
	return err
}
