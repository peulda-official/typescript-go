// C ABI: 앱(iOS Swift, Android JNI)이 부르는 검사기. -buildmode=c-archive로 묶는다(build.sh).
//
//	int   savehome_codecheck_init(const char *api);   // sandbox-api.d.ts 내용. 0이면 성공
//	char *savehome_codecheck(const char *code, const char *snapshot, int lineOffset);
//	      // 문제가 없거나 검사기를 못 쓰면 "", 있으면 모델에 돌려줄 글(FormatProblems). savehome_codecheck_free로 푼다
//	void  savehome_codecheck_free(char *p);
//
// 검사기가 죽거나(panic) 아직 준비되지 않았으면 막지 않는다(""): 코드는 기기에서 그대로 돌고, 오류는 실행이 알려 준다.
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"sync"
	"unsafe"

	"github.com/microsoft/typescript-go/savehome/codecheck"
)

var (
	mu      sync.Mutex
	checker *codecheck.Checker
)

//export savehome_codecheck_init
func savehome_codecheck_init(api *C.char) (status C.int) {
	mu.Lock()
	defer mu.Unlock()
	defer func() {
		if recover() != nil {
			checker, status = nil, 2
		}
	}()
	c, err := codecheck.New(C.GoString(api))
	if err != nil {
		return 1
	}
	checker = c
	return 0
}

//export savehome_codecheck
func savehome_codecheck(code, snapshot *C.char, lineOffset C.int) (out *C.char) {
	mu.Lock()
	defer mu.Unlock()
	text := ""
	func() {
		defer func() {
			if recover() != nil {
				// 다음 검사에서 망가진 Program을 다시 쓰지 않는다
				checker, text = nil, ""
			}
		}()
		if checker == nil || code == nil {
			return
		}
		source := C.GoString(code)
		snap := ""
		if snapshot != nil {
			snap = C.GoString(snapshot)
		}
		if problems := checker.Check(source, snap); len(problems) > 0 {
			text = codecheck.FormatProblems(source, problems, int(lineOffset))
		}
	}()
	return C.CString(text)
}

//export savehome_codecheck_free
func savehome_codecheck_free(p *C.char) { C.free(unsafe.Pointer(p)) }

func main() {}
