//go:build android

package androidx

/*
#include <jni.h>

static inline jint in_len(JNIEnv* e, jbyteArray a) { return (*e)->GetArrayLength(e, a); }
static inline void in_copy(JNIEnv* e, jbyteArray a, void* p, jint n) { (*e)->GetByteArrayRegion(e, a, 0, n, (jbyte*)p); }
*/
import "C"

import (
	"sync"
	"unsafe"
)

// InputMode is what the focused field holds; the numbers are the ones in scripts/android/SecureInput.java.
type InputMode int32

const (
	InputPlain       InputMode = 0
	InputSecret      InputMode = 1
	InputSecretLines InputMode = 2
	InputWipe        InputMode = 3
)

var (
	typedMu sync.Mutex
	typed   func(deletes int, text []byte)
)

// SetInput tells the keyboard what kind of field has the focus and sends its edits to fn, on
// Android's own UI thread; fn owns the bytes. InputWipe only forgets what was typed: the field that has
// the focus still gets the next edit, and fn is not used.
func SetInput(mode InputMode, fn func(deletes int, text []byte)) error {
	if mode != InputWipe {
		typedMu.Lock()
		typed = fn
		typedMu.Unlock()
	}
	return Run(func(j *J) error {
		j.AppVoid("io.github.herryg91.sandi.SecureInput", "apply", "(Landroid/app/Activity;I)V", j.Activity(), int32(mode))
		return nil
	})
}

// ClipboardText is the text on the clipboard, or nothing when the app may not read it.
func ClipboardText() string {
	var text string
	_ = Run(func(j *J) error {
		cm := j.Call(j.App(), "getSystemService", "(Ljava/lang/String;)Ljava/lang/Object;", j.Str([]byte("clipboard")))
		clip := j.Call(cm, "getPrimaryClip", "()Landroid/content/ClipData;")
		if clip == 0 || j.Int(clip, "getItemCount", "()I") == 0 {
			return nil
		}
		item := j.Call(clip, "getItemAt", "(I)Landroid/content/ClipData$Item;", int32(0))
		if t := j.Call(item, "getText", "()Ljava/lang/CharSequence;"); t != 0 {
			text = j.GoStr(j.Call(t, "toString", "()Ljava/lang/String;"))
		}
		return nil
	})
	return text
}

//export Java_io_github_herryg91_sandi_SecureInput_typed
func Java_io_github_herryg91_sandi_SecureInput_typed(e *C.JNIEnv, _ C.jclass, deletes C.jint, text C.jbyteArray) {
	b := make([]byte, int(C.in_len(e, text)))
	if len(b) > 0 {
		C.in_copy(e, text, unsafe.Pointer(&b[0]), C.jint(len(b)))
	}
	typedMu.Lock()
	fn := typed
	typedMu.Unlock()
	if fn == nil {
		clear(b)
		return
	}
	fn(int(deletes), b)
}
