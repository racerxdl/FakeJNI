package main

import (
	"flag"
	"fmt"
	"github.com/racerxdl/FakeJNI/fakejni"
	"github.com/racerxdl/FakeJNI/gojni"
	"github.com/racerxdl/FakeJNI/java"
	"unsafe"
)

/*
#cgo CFLAGS: -I${SRCDIR}/../fakejni/include
#cgo LDFLAGS: -ldl
#include <stdlib.h>
#include <dlfcn.h>
#include <jni.h>

typedef jint (*JNI_OnLoad_t)(JavaVM *, void *);
typedef void (*Java_HelloJNI_sayHello_t)(JNIEnv *, jobject, jstring);

jint callOnLoad(void *onload, JavaVM *vm, void *reserved) {
	if (onload != NULL) {
		return ((JNI_OnLoad_t)onload)(vm, reserved);
	}

	return JNI_ERR;
}

void callJava_HelloJNI_sayHello(
	void *sayHello,
	JNIEnv *env,
	jobject receiver,
	jstring arg
) {
	if (sayHello != NULL) {
		((Java_HelloJNI_sayHello_t)sayHello)(env, receiver, arg);
	}
}
*/
import "C"

func tryCallOnload(jvm, libhandle unsafe.Pointer) bool {
	// JNI_OnLoad might not exist, but when it does, call it before any native method.
	funcName := C.CString("JNI_OnLoad")
	defer C.free(unsafe.Pointer(funcName))

	onload := C.dlsym(libhandle, funcName)
	if onload == nil {
		return false
	}
	C.callOnLoad(onload, (*C.JavaVM)(jvm), nil)
	return true
}

func main() {
	libraryPath := flag.String("library", "./java/libhello.so", "path to the JNI shared library")
	flag.Parse()

	jvm := fakejni.GetJVM()
	jnienv := fakejni.GetJNIEnv()
	jni := gojni.GetJNI()
	java.InitBasicJava(jni)

	libName := C.CString(*libraryPath)
	defer C.free(unsafe.Pointer(libName))

	handle := C.dlopen(libName, C.RTLD_LAZY)
	if handle == nil {
		panic(fmt.Sprintf("error opening %s", *libraryPath))
	}

	defer func() {
		if r := C.dlclose(handle); r != 0 {
			panic(fmt.Sprintf("error closing %s", *libraryPath))
		}
	}()

	if !tryCallOnload(jvm, handle) {
		fmt.Println("No JNI_OnLoad function; skipping")
	}

	funcName := C.CString("Java_HelloJNI_sayHello")
	defer C.free(unsafe.Pointer(funcName))

	sayHello := C.dlsym(handle, funcName)
	if sayHello == nil {
		panic("cannot find function Java_HelloJNI_sayHello")
	}

	jni.AddClass("HelloJNI")
	helloClass, err := jni.FindClass("HelloJNI")
	if err != nil {
		panic(err)
	}
	receiver := jni.AllocObject(gojni.ArgTypeJObject, helloClass, nil)

	str, err := jni.NewStringUTF("Hello from Go!")
	if err != nil {
		panic(err)
	}
	C.callJava_HelloJNI_sayHello(
		sayHello,
		(*C.JNIEnv)(jnienv),
		C.jobject(receiver),
		C.jstring(str),
	)
}
