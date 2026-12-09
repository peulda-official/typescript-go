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

func testCheck(code string, lineOffset int) string {
	c := C.CString(code)
	defer C.free(unsafe.Pointer(c))
	out := savehome_codecheck(c, C.int(lineOffset))
	defer savehome_codecheck_free(out)
	return C.GoString(out)
}
