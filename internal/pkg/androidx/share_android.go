//go:build android

package androidx

import "errors"

func BackupCacheInfo() (directory string, boot int32, elapsed int64, err error) {
	err = Run(func(j *J) error {
		root := j.Call(j.App(), "getCacheDir", "()Ljava/io/File;")
		directory = j.GoStr(j.Call(root, "getAbsolutePath", "()Ljava/lang/String;"))
		cr := j.Call(j.App(), "getContentResolver", "()Landroid/content/ContentResolver;")
		_, count := j.invoke(1, 0, "android/provider/Settings$Global", "getInt",
			"(Landroid/content/ContentResolver;Ljava/lang/String;I)I", []any{cr, j.Str([]byte("boot_count")), int32(-1)})
		_, elapsed = j.invoke(1, 0, "android/os/SystemClock", "elapsedRealtime", "()J", nil)
		boot = int32(count)
		if directory == "" || boot < 0 || elapsed < 0 {
			return errors.New("backup clock unavailable")
		}
		return nil
	})
	return
}

func ShareBackupURI(uri, name string, authorize func() bool) error {
	return Run(func(j *J) error {
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(uri)))
		intent := j.New("android/content/Intent", "(Ljava/lang/String;)V", j.Str([]byte("android.intent.action.SEND")))
		j.Call(intent, "setType", "(Ljava/lang/String;)Landroid/content/Intent;", j.Str([]byte("application/octet-stream")))
		j.Call(intent, "putExtra", "(Ljava/lang/String;Landroid/os/Parcelable;)Landroid/content/Intent;",
			j.Str([]byte("android.intent.extra.STREAM")), u)
		j.Call(intent, "putExtra", "(Ljava/lang/String;Ljava/lang/String;)Landroid/content/Intent;",
			j.Str([]byte("android.intent.extra.TITLE")), j.Str([]byte(name)))
		cr := j.Call(j.App(), "getContentResolver", "()Landroid/content/ContentResolver;")
		clip := j.Static("android/content/ClipData", "newUri",
			"(Landroid/content/ContentResolver;Ljava/lang/CharSequence;Landroid/net/Uri;)Landroid/content/ClipData;",
			cr, j.Str([]byte(name)), u)
		j.Void(intent, "setClipData", "(Landroid/content/ClipData;)V", clip)
		j.Call(intent, "addFlags", "(I)Landroid/content/Intent;", int32(1))
		chooser := j.Static("android/content/Intent", "createChooser",
			"(Landroid/content/Intent;Ljava/lang/CharSequence;)Landroid/content/Intent;", intent, nil)
		if !authorize() {
			return errors.New("backup cancelled")
		}
		j.Void(Ref(j.act), "startActivity", "(Landroid/content/Intent;)V", chooser)
		return nil
	})
}

func RevokeBackupURI(uri string) {
	_ = Run(func(j *J) error {
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(uri)))
		j.Void(j.App(), "revokeUriPermission", "(Landroid/net/Uri;I)V", u, int32(1))
		return nil
	})
}
