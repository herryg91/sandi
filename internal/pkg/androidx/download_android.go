//go:build android

package androidx

import "errors"

const (
	contentResolver = "()Landroid/content/ContentResolver;"
	contentValues   = "android/content/ContentValues"
	resolverQuery   = "(Landroid/net/Uri;[Ljava/lang/String;Ljava/lang/String;[Ljava/lang/String;Ljava/lang/String;)Landroid/database/Cursor;"
)

func CreatePendingDownload(folder, name string) (row string, err error) {
	err = Run(func(j *J) error {
		if j.SDK() < 29 {
			return errors.New("backup downloads require Android 10")
		}
		cr := j.Call(j.App(), "getContentResolver", contentResolver)
		collection := j.Static("android/provider/MediaStore$Downloads", "getContentUri",
			"(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte("external_primary")))
		values := j.New(contentValues, "()V")
		for _, field := range [][2]string{{"_display_name", name}, {"mime_type", "application/octet-stream"}, {"relative_path", folder}} {
			j.Void(values, "put", "(Ljava/lang/String;Ljava/lang/String;)V", j.Str([]byte(field[0])), j.Str([]byte(field[1])))
		}
		one := j.Static("java/lang/Integer", "valueOf", "(I)Ljava/lang/Integer;", int32(1))
		j.Void(values, "put", "(Ljava/lang/String;Ljava/lang/Integer;)V", j.Str([]byte("is_pending")), one)
		u := j.Call(cr, "insert", "(Landroid/net/Uri;Landroid/content/ContentValues;)Landroid/net/Uri;", collection, values)
		if j.Err() != nil || u == 0 {
			return errors.New("backup document unavailable")
		}
		row = j.GoStr(j.Call(u, "toString", "()Ljava/lang/String;"))
		if row == "" {
			return errors.New("backup document unavailable")
		}
		return nil
	})
	return
}

func DeletePendingDownload(row string) {
	_ = Run(func(j *J) error {
		cr := j.Call(j.App(), "getContentResolver", contentResolver)
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(row)))
		j.Int(cr, "delete", "(Landroid/net/Uri;Ljava/lang/String;[Ljava/lang/String;)I", u, j.Str([]byte("is_pending=1")), nil)
		return nil
	})
}

func PublishPendingDownload(row, folder string, size int64) (name string, err error) {
	err = Run(func(j *J) error {
		cr := j.Call(j.App(), "getContentResolver", contentResolver)
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(row)))
		values := j.New(contentValues, "()V")
		zero := j.Static("java/lang/Integer", "valueOf", "(I)Ljava/lang/Integer;", int32(0))
		j.Void(values, "put", "(Ljava/lang/String;Ljava/lang/Integer;)V", j.Str([]byte("is_pending")), zero)
		count := j.Int(cr, "update", "(Landroid/net/Uri;Landroid/content/ContentValues;Ljava/lang/String;[Ljava/lang/String;)I",
			u, values, j.Str([]byte("is_pending=1")), nil)
		if count != 1 || j.Err() != nil {
			return errors.New("backup publication unconfirmed")
		}
		cursor := j.Call(cr, "query", resolverQuery,
			u, j.StrArray("_display_name", "relative_path", "is_pending", "_size"), nil, nil, nil)
		if cursor == 0 {
			return errors.New("backup publication unconfirmed")
		}
		defer j.Void(cursor, "close", "()V")
		if !j.Bool(cursor, "moveToFirst", "()Z") {
			return errors.New("backup publication unconfirmed")
		}
		name = j.GoStr(j.Call(cursor, "getString", "(I)Ljava/lang/String;", int32(0)))
		location := j.GoStr(j.Call(cursor, "getString", "(I)Ljava/lang/String;", int32(1)))
		if location != folder || j.Int(cursor, "getInt", "(I)I", int32(2)) != 0 ||
			j.Long(cursor, "getLong", "(I)J", int32(3)) != size {
			return errors.New("backup publication unconfirmed")
		}
		return nil
	})
	return
}
