//go:build android

package androidx

/*
#include <jni.h>
*/
import "C"

import "sync/atomic"

var pressed atomic.Pointer[func(id uint64)]

// ShowNodes replaces what TalkBack finds in the window; see scripts/android/ScreenReader.java for numbers.
// fn gets the presses, on Android's own UI thread.
func ShowNodes(names []string, numbers string, fn func(id uint64)) error {
	pressed.Store(&fn)
	return Run(func(j *J) error {
		j.AppVoid("io.github.herryg91.sandi.ScreenReader", "show", "(Landroid/app/Activity;[Ljava/lang/String;Ljava/lang/String;)V", j.Activity(), j.StrArray(names...), j.Str([]byte(numbers)))
		return j.Err()
	})
}

//export Java_io_github_herryg91_sandi_ScreenReader_pressed
func Java_io_github_herryg91_sandi_ScreenReader_pressed(e *C.JNIEnv, _ C.jclass, id C.jlong) {
	if fn := pressed.Load(); fn != nil {
		(*fn)(uint64(id)) // #nosec G115 -- the number that ShowNodes was given
	}
}
