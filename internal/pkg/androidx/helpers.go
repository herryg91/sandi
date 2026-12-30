//go:build android

package androidx

/*
#include <jni.h>
#include <stdlib.h>
#include <string.h>

char* sa_call(JNIEnv* e, int mode, jobject o, const char* cls, const char* n, const char* s,
              char kind, jvalue* a, jobject* obj, jlong* prim);
*/
import "C"

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"
)

// invoke marshals the arguments (nil, Ref, int32, int64, bool), calls Java through sa_call and
// records a Java exception as the J's error. mode 0 is an instance method of o, 1 a static method
// of class, 2 a constructor of class, 3 a static method of the class o.
func (j *J) invoke(mode C.int, o Ref, class, name, sig string, a []any) (Ref, int64) {
	if j.err != nil {
		return 0, 0
	}
	if (mode == 0 || mode == 3) && o == 0 {
		j.err = fmt.Errorf("androidx: %s on null", name)
		return 0, 0
	}
	kind := byte('V')
	if i := strings.LastIndexByte(sig, ')'); i >= 0 && i+1 < len(sig) {
		kind = sig[i+1]
	}
	if kind == '[' {
		kind = 'L'
	}
	var args *C.jvalue
	if len(a) > 0 {
		p := C.calloc(C.size_t(len(a)), 8)
		defer C.free(p)
		for i, v := range a {
			slot := unsafe.Add(p, 8*i)
			switch x := v.(type) {
			case nil:
			case Ref:
				*(*C.jobject)(slot) = C.jobject(x)
			case int32:
				*(*C.jint)(slot) = C.jint(x)
			case int64:
				*(*C.jlong)(slot) = C.jlong(x)
			case bool:
				if x {
					*(*C.jboolean)(slot) = 1
				}
			default:
				j.err = fmt.Errorf("androidx: %s: argument of type %T", name, v)
				return 0, 0
			}
		}
		args = (*C.jvalue)(p)
	}
	cc, cn, cs := C.CString(class), C.CString(name), C.CString(sig)
	defer C.free(unsafe.Pointer(cc))
	defer C.free(unsafe.Pointer(cn))
	defer C.free(unsafe.Pointer(cs))
	var obj C.jobject
	var prim C.jlong
	if msg := C.sa_call(j.e, mode, C.jobject(o), cc, cn, cs, C.char(kind), args, &obj, &prim); msg != nil {
		defer C.free(unsafe.Pointer(msg))
		j.err = errors.New(name + ": " + C.GoString(msg))
		return 0, 0
	}
	return Ref(obj), int64(prim)
}
