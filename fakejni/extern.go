package fakejni

/*
#include "fakejni.h"
*/
import "C"
import "unsafe"

func GetJNIEnv() unsafe.Pointer {
	return C.GetJNIEnv()
}

func GetJVM() unsafe.Pointer {
	return C.GetJVM()
}
