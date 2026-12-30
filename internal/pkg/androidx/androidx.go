//go:build android

package androidx

/*
#include <jni.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>
#include <android/native_activity.h>

#cgo LDFLAGS: -landroid

// sa_exc clears a pending Java exception and returns its toString() (malloc'd), or NULL.
static char* sa_exc(JNIEnv* e) {
	if (!(*e)->ExceptionCheck(e)) return NULL;
	jthrowable t = (*e)->ExceptionOccurred(e);
	(*e)->ExceptionClear(e);
	jclass oc = (*e)->FindClass(e, "java/lang/Object");
	jmethodID ts = (*e)->GetMethodID(e, oc, "toString", "()Ljava/lang/String;");
	jstring s = (jstring)(*e)->CallObjectMethod(e, t, ts);
	if ((*e)->ExceptionCheck(e) || s == NULL) { (*e)->ExceptionClear(e); return strdup("java exception"); }
	const char* c = (*e)->GetStringUTFChars(e, s, 0);
	char* r = strdup(c);
	(*e)->ReleaseStringUTFChars(e, s, c);
	return r;
}

// sa_call looks a method up and calls it. mode 0: an instance method of o; 1: a static method of
// cls; 2: a constructor of cls; 3: a static method of the class o. kind is the return type: L object, V void, Z boolean, I int, J long.
char* sa_call(JNIEnv* e, int mode, jobject o, const char* cls, const char* n, const char* s,
              char kind, jvalue* a, jobject* obj, jlong* prim) {
	jclass c = mode == 0 ? (*e)->GetObjectClass(e, o) : mode == 3 ? (jclass)o : (*e)->FindClass(e, cls);
	if (c == NULL) { char* x = sa_exc(e); return x ? x : strdup("class not found"); }
	jmethodID m = mode == 1 || mode == 3 ? (*e)->GetStaticMethodID(e, c, n, s)
	                        : (*e)->GetMethodID(e, c, mode == 2 ? "<init>" : n, s);
	if (m == NULL) { char* x = sa_exc(e); return x ? x : strdup("method not found"); }
	if (mode == 2) { *obj = (*e)->NewObjectA(e, c, m, a); return sa_exc(e); }
	switch (kind) {
	case 'L': *obj = mode ? (*e)->CallStaticObjectMethodA(e, c, m, a) : (*e)->CallObjectMethodA(e, o, m, a); break;
	case 'Z': *prim = mode ? (*e)->CallStaticBooleanMethodA(e, c, m, a) : (*e)->CallBooleanMethodA(e, o, m, a); break;
	case 'I': *prim = mode ? (*e)->CallStaticIntMethodA(e, c, m, a) : (*e)->CallIntMethodA(e, o, m, a); break;
	case 'J': *prim = mode ? (*e)->CallStaticLongMethodA(e, c, m, a) : (*e)->CallLongMethodA(e, o, m, a); break;
	default:
		if (mode) (*e)->CallStaticVoidMethodA(e, c, m, a); else (*e)->CallVoidMethodA(e, o, m, a);
	}
	return sa_exc(e);
}

// sa_str makes a java.lang.String from UTF-8 bytes (NewStringUTF wants modified UTF-8) and zeroes
// the Java byte array it went through, so a copied password is left only in the String.
static jobject sa_str(JNIEnv* e, const void* p, jint n) {
	jbyteArray b = (*e)->NewByteArray(e, n);
	if (b == NULL) return NULL;
	if (n > 0) (*e)->SetByteArrayRegion(e, b, 0, n, (const jbyte*)p);
	jclass sc = (*e)->FindClass(e, "java/lang/String");
	jmethodID ctor = (*e)->GetMethodID(e, sc, "<init>", "([BLjava/lang/String;)V");
	jobject s = (*e)->NewObject(e, sc, ctor, b, (*e)->NewStringUTF(e, "UTF-8"));
	if (n > 0) {
		jbyte* z = (jbyte*)calloc((size_t)n, 1);
		if (z != NULL) { (*e)->SetByteArrayRegion(e, b, 0, n, z); free(z); }
	}
	(*e)->DeleteLocalRef(e, b);
	return s;
}

// sa_utf8 returns a String's UTF-8 bytes as a Java byte array.
static jobject sa_utf8(JNIEnv* e, jobject s) {
	jclass sc = (*e)->FindClass(e, "java/lang/String");
	jmethodID gb = (*e)->GetMethodID(e, sc, "getBytes", "(Ljava/lang/String;)[B");
	return (*e)->CallObjectMethod(e, s, gb, (*e)->NewStringUTF(e, "UTF-8"));
}

static jobject sa_bytes(JNIEnv* e, const void* p, jint n) {
	jbyteArray a = (*e)->NewByteArray(e, n);
	if (a != NULL && n > 0) (*e)->SetByteArrayRegion(e, a, 0, n, (const jbyte*)p);
	return a;
}
static jint sa_len(JNIEnv* e, jobject a) { return (*e)->GetArrayLength(e, (jarray)a); }
static void sa_copy(JNIEnv* e, jobject a, void* p, jint n) { (*e)->GetByteArrayRegion(e, (jbyteArray)a, 0, n, (jbyte*)p); }
static jobject sa_strArray(JNIEnv* e, jint n) {
	return (*e)->NewObjectArray(e, n, (*e)->FindClass(e, "java/lang/String"), NULL);
}
static void sa_setElem(JNIEnv* e, jobject a, jint i, jobject v) { (*e)->SetObjectArrayElement(e, (jobjectArray)a, i, v); }

static jint sa_sdk(JNIEnv* e) {
	jclass c = (*e)->FindClass(e, "android/os/Build$VERSION");
	jfieldID f = (*e)->GetStaticFieldID(e, c, "SDK_INT", "I");
	return (*e)->GetStaticIntField(e, c, f);
}

// sa_appCtx returns a global ref to the application context: it lives as long as the process,
// unlike the activity ref Fyne replaces on every onResume.
static jobject sa_appCtx(JNIEnv* e, jobject act) {
	jclass c = (*e)->GetObjectClass(e, act);
	jmethodID m = (*e)->GetMethodID(e, c, "getApplicationContext", "()Landroid/content/Context;");
	jobject a = (*e)->CallObjectMethod(e, act, m);
	if ((*e)->ExceptionCheck(e) || a == NULL) { (*e)->ExceptionClear(e); return NULL; }
	return (*e)->NewGlobalRef(e, a);
}

// sa_secure adds FLAG_SECURE through the NDK. Window.addFlags must run on the UI thread; the NDK
// call posts the change there. NativeActivity.mNativeHandle is the ANativeActivity* (research T013).
static char* sa_secure(JNIEnv* e, jobject act) {
	jclass c = (*e)->FindClass(e, "android/app/NativeActivity");
	if (c == NULL) { char* x = sa_exc(e); return x ? x : strdup("no NativeActivity"); }
	jfieldID f = (*e)->GetFieldID(e, c, "mNativeHandle", "J");
	if (f == NULL) { char* x = sa_exc(e); return x ? x : strdup("no mNativeHandle"); }
	jlong h = (*e)->GetLongField(e, act, f);
	if (h == 0) return strdup("mNativeHandle is 0");
	ANativeActivity_setWindowFlags((ANativeActivity*)(intptr_t)h, 0x00002000, 0);
	return NULL;
}

static jint sa_push(JNIEnv* e, jint n) { return (*e)->PushLocalFrame(e, n); }
static void sa_pop(JNIEnv* e) { (*e)->PopLocalFrame(e, NULL); }
*/
import "C"

import (
	"errors"
	"sync"
	"unsafe"

	"fyne.io/fyne/v2/driver"
)

// Ref is a Java object reference, valid inside the Run call that made it.
type Ref uintptr

// J calls Java on one JVM-attached thread. After the first failure every call is skipped and
// returns a zero value; Run returns that failure.
type J struct {
	e   *C.JNIEnv
	act C.jobject
	err error
}

var (
	appMu  sync.Mutex
	appCtx C.jobject
)

// Run runs fn on a thread attached to the JVM, inside a local reference frame.
func Run(fn func(j *J) error) error {
	return driver.RunNative(func(c any) error {
		ac, ok := c.(*driver.AndroidContext)
		if !ok || ac.Env == 0 || ac.Ctx == 0 {
			return errors.New("androidx: no Android context")
		}
		// Env is a JNIEnv* held as a uintptr; read the field as a pointer.
		j := &J{e: *(**C.JNIEnv)(unsafe.Pointer(&ac.Env)), act: C.jobject(ac.Ctx)}
		appMu.Lock()
		if appCtx == 0 {
			appCtx = C.sa_appCtx(j.e, j.act)
		}
		appMu.Unlock()
		if appCtx == 0 {
			return errors.New("androidx: no application context")
		}
		C.sa_push(j.e, 64)
		defer C.sa_pop(j.e)
		if err := fn(j); err != nil {
			return err
		}
		return j.err
	})
}

// SecureWindow blocks screenshots, screen recording and the recent-apps preview (FR-027). Fyne
// makes a new activity after some configuration changes, so it is called on every return to the
// foreground.
func SecureWindow() error {
	return Run(func(j *J) error {
		if s := C.sa_secure(j.e, j.act); s != nil {
			defer C.free(unsafe.Pointer(s))
			return errors.New("androidx: " + C.GoString(s))
		}
		return nil
	})
}

// App is the application context.
func (j *J) App() Ref { return Ref(appCtx) }

// Activity is the activity on screen when Run started.
func (j *J) Activity() Ref { return Ref(j.act) }

// AppVoid calls a static method that returns nothing, of a class in this app: threads made by Go find
// only the system's classes by name.
func (j *J) AppVoid(class, name, sig string, a ...any) {
	loader := j.Call(j.Activity(), "getClassLoader", "()Ljava/lang/ClassLoader;")
	c := j.Call(loader, "loadClass", "(Ljava/lang/String;)Ljava/lang/Class;", j.Str([]byte(class)))
	j.invoke(3, c, "", name, sig, a)
}

// SDK is Build.VERSION.SDK_INT.
func (j *J) SDK() int32 { return int32(C.sa_sdk(j.e)) }

func (j *J) Call(o Ref, name, sig string, a ...any) Ref {
	r, _ := j.invoke(0, o, "", name, sig, a)
	return r
}

func (j *J) Void(o Ref, name, sig string, a ...any) { j.invoke(0, o, "", name, sig, a) }

func (j *J) Bool(o Ref, name, sig string, a ...any) bool {
	_, p := j.invoke(0, o, "", name, sig, a)
	return p != 0
}

func (j *J) Int(o Ref, name, sig string, a ...any) int32 {
	_, p := j.invoke(0, o, "", name, sig, a)
	return int32(p)
}

func (j *J) Long(o Ref, name, sig string, a ...any) int64 {
	_, p := j.invoke(0, o, "", name, sig, a)
	return p
}

// Static calls a static method that returns an object or nothing.
func (j *J) Static(class, name, sig string, a ...any) Ref {
	r, _ := j.invoke(1, 0, class, name, sig, a)
	return r
}

func (j *J) StaticBool(class, name, sig string, a ...any) bool {
	_, p := j.invoke(1, 0, class, name, sig, a)
	return p != 0
}

func (j *J) New(class, sig string, a ...any) Ref {
	r, _ := j.invoke(2, 0, class, "<init>", sig, a)
	return r
}

// Str makes a Java String from UTF-8 bytes; the bytes are not kept.
func (j *J) Str(b []byte) Ref {
	if j.err != nil {
		return 0
	}
	var p unsafe.Pointer
	if len(b) > 0 {
		p = unsafe.Pointer(&b[0])
	}
	return Ref(C.sa_str(j.e, p, C.jint(len(b))))
}

// GoStr returns a Java String as Go text.
func (j *J) GoStr(s Ref) string {
	if j.err != nil || s == 0 {
		return ""
	}
	return string(j.GoBytes(Ref(C.sa_utf8(j.e, C.jobject(s))), -1))
}

// Bytes makes a Java byte array holding a copy of b.
func (j *J) Bytes(b []byte) Ref {
	if j.err != nil {
		return 0
	}
	var p unsafe.Pointer
	if len(b) > 0 {
		p = unsafe.Pointer(&b[0])
	}
	return Ref(C.sa_bytes(j.e, p, C.jint(len(b))))
}

// GoBytes copies the first n bytes of a Java byte array, or all of it when n < 0.
func (j *J) GoBytes(a Ref, n int) []byte {
	if j.err != nil || a == 0 {
		return nil
	}
	if n < 0 {
		n = int(C.sa_len(j.e, C.jobject(a)))
	}
	out := make([]byte, n)
	if n > 0 {
		C.sa_copy(j.e, C.jobject(a), unsafe.Pointer(&out[0]), C.jint(n))
	}
	return out
}

// StrArray makes a String[] of the given texts.
func (j *J) StrArray(items ...string) Ref {
	if j.err != nil {
		return 0
	}
	a := C.sa_strArray(j.e, C.jint(len(items)))
	for i, s := range items {
		C.sa_setElem(j.e, a, C.jint(i), C.jobject(j.Str([]byte(s))))
	}
	return Ref(a)
}

// Err is the first failure so far.
func (j *J) Err() error { return j.err }
