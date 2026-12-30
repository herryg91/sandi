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

// createEmpty makes an empty document in the folder at the document-in-tree URI parent.
func createEmpty(parent, name string) (Doc, error) {
	var d Doc
	err := androidx.Run(func(j *androidx.J) error {
		dir := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(parent)))
		u := j.Static(dc, "createDocument",
			"(Landroid/content/ContentResolver;Landroid/net/Uri;Ljava/lang/String;Ljava/lang/String;)Landroid/net/Uri;",
			j.Call(j.App(), "getContentResolver", resolver), dir, j.Str([]byte("application/octet-stream")), j.Str([]byte(name)))
		if j.Err() == nil && u == 0 {
			return errors.New("saf: the provider did not create the document")
		}
		d.Loc = j.GoStr(j.Call(u, "toString", "()Ljava/lang/String;"))
		d.Name, d.Flags = stat(j, u)
		return nil
	})
	return d, mapErr(err)
}
