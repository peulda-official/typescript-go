package main

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

func testInit(api string) int {
	s := C.CString(api)
	defer C.free(unsafe.Pointer(s))
	return int(savehome_codecheck_init(s))
}

func testCheck(code, snapshot string, lineOffset int) string {
	c, s := C.CString(code), C.CString(snapshot)
	defer C.free(unsafe.Pointer(c))
	defer C.free(unsafe.Pointer(s))
	out := savehome_codecheck(c, s, C.int(lineOffset))
	defer savehome_codecheck_free(out)
	return C.GoString(out)
}
