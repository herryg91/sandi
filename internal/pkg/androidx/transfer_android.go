//go:build android

package androidx

/*
#include <jni.h>

static inline jint tp_len(JNIEnv* e, jbyteArray a) { return (*e)->GetArrayLength(e, a); }
static inline void tp_copy(JNIEnv* e, jbyteArray a, void* p, jint n) { (*e)->GetByteArrayRegion(e, a, 0, n, (jbyte*)p); }
*/
import "C"

import (
	"sync"
	"unsafe"
)

const transferPicker = "io.github.herryg91.sandi.TransferPicker"

var (
	pickMu  sync.Mutex
	pickID  int64
	picking = map[int64]func(string){}
)

// PickDocument asks the system for one local document to read, or for a folder to make one in. answer
// gets its location once, or "" for none, on Android's own UI thread. done closes the picker and gives up
// the access to what was picked; it may be called more than once.
func PickDocument(folder bool, answer func(loc string)) (done func(), err error) {
	pickMu.Lock()
	pickID++
	id := pickID
	picking[id] = answer
	pickMu.Unlock()
	done = sync.OnceFunc(func() {
		pickMu.Lock()
		delete(picking, id)
		pickMu.Unlock()
		_ = Run(func(j *J) error {
			j.AppVoid(transferPicker, "finish", "(Landroid/app/Activity;J)V", j.Activity(), id)
			return nil
		})
	})
	err = Run(func(j *J) error {
		j.AppVoid(transferPicker, "start", "(Landroid/app/Activity;JZ)V", j.Activity(), id, folder)
		return nil
	})
	return done, err
}

//export Java_io_github_herryg91_sandi_TransferPicker_picked
func Java_io_github_herryg91_sandi_TransferPicker_picked(e *C.JNIEnv, _ C.jclass, id C.jlong, loc C.jbyteArray) {
	b := make([]byte, int(C.tp_len(e, loc)))
	if len(b) > 0 {
		C.tp_copy(e, loc, unsafe.Pointer(&b[0]), C.jint(len(b)))
	}
	pickMu.Lock()
	answer := picking[int64(id)]
	delete(picking, int64(id))
	pickMu.Unlock()
	if answer != nil {
		answer(string(b))
	}
}
